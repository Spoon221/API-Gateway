package config

import (
	"fmt"
	"strconv"
	"time"

	"github.com/spf13/viper"
)

// Config содержит все настройки приложения
type Config struct {
	Port             int           `mapstructure:"PORT"`
	MetricsPort      int           `mapstructure:"METRICS_PORT"`
	RedisURL         string        `mapstructure:"REDIS_URL"`
	JWTSecret        string        `mapstructure:"JWT_SECRET"`
	CacheTTL         time.Duration `mapstructure:"CACHE_TTL"`
	RateLimitConfig  RateLimitConfig
	UpstreamServices map[string]UpstreamService
}

// RateLimitConfig настройки rate limiting
type RateLimitConfig struct {
	RequestsPerSecond int           `mapstructure:"RATE_LIMIT_RPS"`
	Burst             int           `mapstructure:"RATE_LIMIT_BURST"`
	Window            time.Duration `mapstructure:"RATE_LIMIT_WINDOW"`
}

// UpstreamService описание upstream сервиса
type UpstreamService struct {
	URL            string        `mapstructure:"url"`
	HealthCheck    string        `mapstructure:"health_check"`
	Timeout        time.Duration `mapstructure:"timeout"`
	Retries        int           `mapstructure:"retries"`
	CircuitBreaker CircuitBreakerConfig
}

// CircuitBreakerConfig настройки circuit breaker
type CircuitBreakerConfig struct {
	FailureThreshold int           `mapstructure:"failure_threshold"`
	SuccessThreshold int           `mapstructure:"success_threshold"`
	Timeout          time.Duration `mapstructure:"timeout"`
}

// Load загружает конфигурацию из файла и переменных окружения
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./configs")

	// Установка значений по умолчанию
	viper.SetDefault("PORT", 8080)
	viper.SetDefault("METRICS_PORT", 9090)
	viper.SetDefault("REDIS_URL", "redis://localhost:6379")
	viper.SetDefault("JWT_SECRET", "your-secret-key")
	viper.SetDefault("CACHE_TTL", "5m")
	viper.SetDefault("RATE_LIMIT_RPS", 100)
	viper.SetDefault("RATE_LIMIT_BURST", 200)
	viper.SetDefault("RATE_LIMIT_WINDOW", "1m")

	// Чтение переменных окружения
	viper.AutomaticEnv()

	// Попытка чтения конфигурационного файла
	if err := viper.ReadInConfig(); err != nil {
		// Если файл не найден, используем значения по умолчанию
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("ошибка чтения конфига: %w", err)
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("ошибка парсинга конфига: %w", err)
	}

	// Парсинг CacheTTL
	if cacheTTLStr := viper.GetString("CACHE_TTL"); cacheTTLStr != "" {
		if ttl, err := time.ParseDuration(cacheTTLStr); err == nil {
			config.CacheTTL = ttl
		}
	}

	// Парсинг RateLimitConfig
	config.RateLimitConfig = RateLimitConfig{
		RequestsPerSecond: viper.GetInt("RATE_LIMIT_RPS"),
		Burst:             viper.GetInt("RATE_LIMIT_BURST"),
		Window:            viper.GetDuration("RATE_LIMIT_WINDOW"),
	}

	// Загрузка upstream сервисов
	config.UpstreamServices = loadUpstreamServices()

	return &config, nil
}

// loadUpstreamServices загружает конфигурацию upstream сервисов
func loadUpstreamServices() map[string]UpstreamService {
	services := make(map[string]UpstreamService)

	// Примеры upstream сервисов
	services["users"] = UpstreamService{
		URL:         "http://users-service:8081",
		HealthCheck: "http://users-service:8081/health",
		Timeout:     30 * time.Second,
		Retries:     3,
		CircuitBreaker: CircuitBreakerConfig{
			FailureThreshold: 5,
			SuccessThreshold: 2,
			Timeout:          60 * time.Second,
		},
	}

	services["orders"] = UpstreamService{
		URL:         "http://orders-service:8082",
		HealthCheck: "http://orders-service:8082/health",
		Timeout:     30 * time.Second,
		Retries:     3,
		CircuitBreaker: CircuitBreakerConfig{
			FailureThreshold: 5,
			SuccessThreshold: 2,
			Timeout:          60 * time.Second,
		},
	}

	services["payments"] = UpstreamService{
		URL:         "http://payments-service:8083",
		HealthCheck: "http://payments-service:8083/health",
		Timeout:     30 * time.Second,
		Retries:     3,
		CircuitBreaker: CircuitBreakerConfig{
			FailureThreshold: 5,
			SuccessThreshold: 2,
			Timeout:          60 * time.Second,
		},
	}

	return services
}

// GetEnvInt получает целочисленное значение из переменной окружения
func GetEnvInt(key string, defaultValue int) int {
	if value := viper.GetString(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
