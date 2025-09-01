package gateway

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"api-gateway/internal/cache"
	"api-gateway/internal/config"
	"api-gateway/internal/logger"
	"api-gateway/internal/middleware"
	"api-gateway/internal/proxy"
	"api-gateway/internal/ratelimit"

	"github.com/gin-gonic/gin"
	"github.com/rs/cors"
)

// Server основной сервер API Gateway
type Server struct {
	config       *config.Config
	proxyService *proxy.Service
	cacheService *cache.Service
	rateLimiter  *ratelimit.Service
	middleware   *middleware.Chain
	logger       logger.Logger
	router       *gin.Engine
	server       *http.Server
}

// NewServer создает новый экземпляр сервера
func NewServer(
	cfg *config.Config,
	proxyService *proxy.Service,
	cacheService *cache.Service,
	rateLimiter *ratelimit.Service,
	middleware *middleware.Chain,
	log logger.Logger,
) *Server {
	// Настройка Gin для продакшена
	if cfg.Port != 8080 { // Не в dev режиме
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	server := &Server{
		config:       cfg,
		proxyService: proxyService,
		cacheService: cacheService,
		rateLimiter:  rateLimiter,
		middleware:   middleware,
		logger:       log,
		router:       router,
	}

	server.setupRoutes()
	return server
}

// setupRoutes настраивает маршруты
func (s *Server) setupRoutes() {
	// Глобальные middleware
	s.router.Use(s.middleware.Logger())
	s.router.Use(s.middleware.Recovery())
	s.router.Use(s.middleware.CORS())
	s.router.Use(s.middleware.Metrics())

	// Health check
	s.router.GET("/health", s.healthCheck)
	s.router.GET("/ready", s.readyCheck)

	// API маршруты
	api := s.router.Group("/api/v1")
	{
		// Публичные маршруты
		api.GET("/status", s.getStatus)

		// Защищенные маршруты
		protected := api.Group("/")
		protected.Use(s.middleware.Auth())
		protected.Use(s.middleware.RateLimit())
		{
			protected.GET("/cache/stats", s.getCacheStats)
			protected.GET("/rate-limit/stats", s.getRateLimitStats)
		}
	}

	// Проксирование к upstream сервисам
	s.setupProxyRoutes()
}

// setupProxyRoutes настраивает маршруты для проксирования
func (s *Server) setupProxyRoutes() {
	for serviceName, serviceConfig := range s.config.UpstreamServices {
		serviceGroup := s.router.Group(fmt.Sprintf("/%s", serviceName))

		// Применяем middleware для каждого сервиса
		serviceGroup.Use(s.middleware.Cache())
		serviceGroup.Use(s.middleware.RateLimit())

		// Проксируем все запросы к upstream сервису
		serviceGroup.Any("/*path", s.proxyHandler(serviceName, serviceConfig))
	}
}

// proxyHandler создает обработчик для проксирования запросов
func (s *Server) proxyHandler(serviceName string, serviceConfig config.UpstreamService) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Param("path")
		if path == "" {
			path = "/"
		}

		// Получаем полный путь
		fullPath := c.Request.URL.Path

		// Проксируем запрос
		response, err := s.proxyService.ForwardRequest(c.Request, serviceName, fullPath)
		if err != nil {
			s.logger.Errorf("Ошибка проксирования к %s: %v", serviceName, err)
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "Service unavailable",
				"service": serviceName,
				"message": err.Error(),
			})
			return
		}

		// Копируем заголовки ответа
		for key, values := range response.Header {
			for _, value := range values {
				c.Header(key, value)
			}
		}

		// Отправляем ответ
		c.Data(response.StatusCode, response.Header.Get("Content-Type"), response.Body)
	}
}

// healthCheck проверка здоровья сервиса
func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
		"service":   "api-gateway",
		"version":   "1.0.0",
	})
}

// readyCheck проверка готовности сервиса
func (s *Server) readyCheck(c *gin.Context) {
	// Проверяем подключение к Redis
	if err := s.cacheService.Ping(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "not ready",
			"error":   "Redis connection failed",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "ready",
		"timestamp": time.Now().UTC(),
		"services": map[string]string{
			"redis": "connected",
			"proxy": "ready",
		},
	})
}

// getStatus возвращает общий статус системы
func (s *Server) getStatus(c *gin.Context) {
	status := gin.H{
		"status":    "operational",
		"timestamp": time.Now().UTC(),
		"uptime":    time.Since(time.Now()).String(),
		"services":  make(map[string]interface{}),
	}

	// Проверяем статус upstream сервисов
	for serviceName, serviceConfig := range s.config.UpstreamServices {
		healthStatus := s.proxyService.CheckHealth(serviceName, serviceConfig.HealthCheck)
		status["services"].(map[string]interface{})[serviceName] = healthStatus
	}

	c.JSON(http.StatusOK, status)
}

// getCacheStats возвращает статистику кэша
func (s *Server) getCacheStats(c *gin.Context) {
	stats := s.cacheService.GetStats()
	c.JSON(http.StatusOK, stats)
}

// getRateLimitStats возвращает статистику rate limiting
func (s *Server) getRateLimitStats(c *gin.Context) {
	stats := s.rateLimiter.GetStats()
	c.JSON(http.StatusOK, stats)
}

// Start запускает сервер
func (s *Server) Start(ctx context.Context) error {
	// Настройка CORS
	corsMiddleware := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
		MaxAge:           86400,
	})

	// Создание HTTP сервера
	s.server = &http.Server{
		Addr:         fmt.Sprintf(":%d", s.config.Port),
		Handler:      corsMiddleware.Handler(s.router),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Запуск сервера в горутине
	go func() {
		s.logger.Infof("Сервер запущен на порту %d", s.config.Port)
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Errorf("Ошибка запуска сервера: %v", err)
		}
	}()

	// Ожидание сигнала завершения
	<-ctx.Done()

	// Graceful shutdown
	s.logger.Info("Начинаю graceful shutdown...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.server.Shutdown(shutdownCtx); err != nil {
		s.logger.Errorf("Ошибка при shutdown: %v", err)
		return err
	}

	s.logger.Info("Сервер успешно остановлен")
	return nil
}
