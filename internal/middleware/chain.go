package middleware

import (
	"api-gateway/internal/cache"
	"api-gateway/internal/logger"
	"api-gateway/internal/ratelimit"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Chain цепочка middleware
type Chain struct {
	logger      logger.Logger
	cache       *cache.Service
	rateLimiter *ratelimit.Service
	jwtSecret   string
}

// NewChain создает новую цепочку middleware
func NewChain(
	logger logger.Logger,
	cache *cache.Service,
	rateLimiter *ratelimit.Service,
	jwtSecret string,
) *Chain {
	return &Chain{
		logger:      logger,
		cache:       cache,
		rateLimiter: rateLimiter,
		jwtSecret:   jwtSecret,
	}
}

// Logger middleware для логирования
func (c *Chain) Logger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		c.logger.Infof("[GIN] %s | %d | %v | %s | %s | %s",
			param.Method,
			param.StatusCode,
			param.Latency,
			param.ClientIP,
			param.Method,
			param.Path,
		)
		return ""
	})
}

// Recovery middleware для восстановления после паники
func (c *Chain) Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		if err, ok := recovered.(string); ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Internal Server Error",
				"message": err,
			})
		}
		c.AbortWithStatus(http.StatusInternalServerError)
	})
}

// CORS middleware для CORS
func (c *Chain) CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		c.Header("Access-Control-Expose-Headers", "Content-Length")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// RateLimit middleware для ограничения скорости запросов
func (c *Chain) RateLimit() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		clientIP := ctx.ClientIP()

		if !c.rateLimiter.Allow(clientIP) {
			ctx.JSON(http.StatusTooManyRequests, gin.H{
				"error":       "Rate limit exceeded",
				"message":     "Too many requests from this IP",
				"retry_after": 60,
			})
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}

// Cache middleware для кэширования
func (c *Chain) Cache() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Пропускаем POST, PUT, DELETE запросы
		if ctx.Request.Method != "GET" {
			ctx.Next()
			return
		}

		// Создаем ключ кэша
		cacheKey := ctx.Request.URL.String()

		// Пытаемся получить из кэша
		if cached, found := c.cache.Get(cacheKey); found {
			ctx.Header("X-Cache", "HIT")
			ctx.JSON(http.StatusOK, cached)
			ctx.Abort()
			return
		}

		// Устанавливаем заголовок
		ctx.Header("X-Cache", "MISS")
		ctx.Next()
	}
}

// Metrics middleware для метрик Prometheus
func (c *Chain) Metrics() gin.HandlerFunc {
	httpRequestsTotal := promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	httpRequestDuration := promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	return func(ctx *gin.Context) {
		start := time.Now()

		ctx.Next()

		duration := time.Since(start).Seconds()

		// Метрики запросов
		httpRequestsTotal.WithLabelValues(
			ctx.Request.Method,
			ctx.FullPath(),
			string(rune(ctx.Writer.Status())),
		).Inc()

		// Метрики длительности
		httpRequestDuration.WithLabelValues(
			ctx.Request.Method,
			ctx.FullPath(),
		).Observe(duration)
	}
}

// Auth middleware для аутентификации JWT
func (c *Chain) Auth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"message": "Authorization header required",
			})
			ctx.Abort()
			return
		}

		// Извлекаем токен
		tokenString := authHeader
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			tokenString = authHeader[7:]
		}

		// Парсим JWT токен
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(c.jwtSecret), nil
		})

		if err != nil || !token.Valid {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"message": "Invalid token",
			})
			ctx.Abort()
			return
		}

		// Добавляем claims в контекст
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			ctx.Set("user_id", claims["user_id"])
			ctx.Set("email", claims["email"])
		}

		ctx.Next()
	}
}
