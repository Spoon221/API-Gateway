package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"api-gateway/internal/cache"
	"api-gateway/internal/config"
	"api-gateway/internal/gateway"
	"api-gateway/internal/logger"
	"api-gateway/internal/metrics"
	"api-gateway/internal/middleware"
	"api-gateway/internal/proxy"
	"api-gateway/internal/ratelimit"
)

func main() {
	// Инициализация логгера
	log := logger.New()
	log.Info("🚀 Запуск высоконагруженного API Gateway")

	// Загрузка конфигурации
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Ошибка загрузки конфигурации:", err)
	}

	// Инициализация метрик
	metricsServer := metrics.NewServer(cfg.MetricsPort)
	go func() {
		if err := metricsServer.Start(); err != nil {
			log.Error("Ошибка запуска метрик:", err)
		}
	}()

	// Инициализация Redis для кэширования и rate limiting
	redisClient, err := cache.NewRedisClient(cfg.RedisURL)
	if err != nil {
		log.Fatal("Ошибка подключения к Redis:", err)
	}
	defer redisClient.Close()

	// Инициализация кэша
	cacheService := cache.NewService(redisClient, cfg.CacheTTL)

	// Инициализация rate limiter
	rateLimiter := ratelimit.NewService(redisClient, ratelimit.RateLimitConfig{
		RequestsPerSecond: cfg.RateLimitConfig.RequestsPerSecond,
		Burst:             cfg.RateLimitConfig.Burst,
		Window:            cfg.RateLimitConfig.Window,
	})

	// Инициализация прокси сервиса
	proxyService := proxy.NewService(cfg.UpstreamServices, log)

	// Инициализация middleware
	middlewareChain := middleware.NewChain(
		log,
		cacheService,
		rateLimiter,
		cfg.JWTSecret,
	)

	// Создание и настройка gateway
	gatewayServer := gateway.NewServer(cfg, proxyService, cacheService, rateLimiter, middlewareChain, log)

	// Graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Обработка сигналов для graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		log.Infof("Получен сигнал: %v, начинаю graceful shutdown", sig)
		cancel()
	}()

	// Запуск gateway
	log.Infof("API Gateway запущен на порту %d", cfg.Port)
	if err := gatewayServer.Start(ctx); err != nil {
		log.Fatal("Ошибка запуска gateway:", err)
	}
}
