package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"go.uber.org/ratelimit"
)

// Service сервис rate limiting
type Service struct {
	client  *redis.Client
	config  RateLimitConfig
	limiter ratelimit.Limiter
}

// RateLimitConfig конфигурация rate limiting
type RateLimitConfig struct {
	RequestsPerSecond int
	Burst             int
	Window            time.Duration
}

// Stats статистика rate limiting
type Stats struct {
	TotalRequests   int64   `json:"total_requests"`
	BlockedRequests int64   `json:"blocked_requests"`
	ActiveUsers     int64   `json:"active_users"`
	AverageRPS      float64 `json:"average_rps"`
}

// NewService создает новый сервис rate limiting
func NewService(client *redis.Client, config RateLimitConfig) *Service {
	limiter := ratelimit.New(config.RequestsPerSecond, ratelimit.Per(time.Second))

	return &Service{
		client:  client,
		config:  config,
		limiter: limiter,
	}
}

// Allow проверяет, разрешен ли запрос для данного IP
func (s *Service) Allow(clientIP string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	key := fmt.Sprintf("rate_limit:%s", clientIP)

	// Получаем текущее количество запросов
	current, err := s.client.Get(ctx, key).Int64()
	if err != nil && err != redis.Nil {
		// В случае ошибки Redis, разрешаем запрос
		return true
	}

	// Проверяем лимит
	if current >= int64(s.config.RequestsPerSecond) {
		// Увеличиваем счетчик заблокированных запросов
		s.client.Incr(ctx, "rate_limit:blocked")
		return false
	}

	// Увеличиваем счетчик запросов
	pipe := s.client.Pipeline()
	pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, s.config.Window)
	pipe.Exec(ctx)

	return true
}

// GetStats возвращает статистику rate limiting
func (s *Service) GetStats() Stats {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	var stats Stats

	// Общее количество запросов
	if total, err := s.client.Get(ctx, "rate_limit:total").Int64(); err == nil {
		stats.TotalRequests = total
	}

	// Заблокированные запросы
	if blocked, err := s.client.Get(ctx, "rate_limit:blocked").Int64(); err == nil {
		stats.BlockedRequests = blocked
	}

	// Активные пользователи (ключи с префиксом rate_limit:)
	pattern := "rate_limit:*"
	keys, err := s.client.Keys(ctx, pattern).Result()
	if err == nil {
		// Исключаем служебные ключи
		activeUsers := 0
		for _, key := range keys {
			if key != "rate_limit:total" && key != "rate_limit:blocked" {
				activeUsers++
			}
		}
		stats.ActiveUsers = int64(activeUsers)
	}

	// Средний RPS (запросов в секунду)
	if stats.TotalRequests > 0 {
		stats.AverageRPS = float64(stats.TotalRequests) / s.config.Window.Seconds()
	}

	return stats
}

// ResetStats сбрасывает статистику
func (s *Service) ResetStats() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pipe := s.client.Pipeline()
	pipe.Del(ctx, "rate_limit:total")
	pipe.Del(ctx, "rate_limit:blocked")

	// Удаляем все ключи rate limiting
	pattern := "rate_limit:*"
	keys, err := s.client.Keys(ctx, pattern).Result()
	if err == nil {
		for _, key := range keys {
			pipe.Del(ctx, key)
		}
	}

	_, err = pipe.Exec(ctx)
	return err
}

// UpdateConfig обновляет конфигурацию rate limiting
func (s *Service) UpdateConfig(config RateLimitConfig) {
	s.config = config
	s.limiter = ratelimit.New(config.RequestsPerSecond, ratelimit.Per(time.Second))
}
