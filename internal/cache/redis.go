package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// Service сервис кэширования
type Service struct {
	client *redis.Client
	ttl    time.Duration
}

// Stats статистика кэша
type Stats struct {
	Hits        int64 `json:"hits"`
	Misses      int64 `json:"misses"`
	KeysCount   int64 `json:"keys_count"`
	MemoryUsage int64 `json:"memory_usage"`
}

// NewRedisClient создает новый Redis клиент
func NewRedisClient(redisURL string) (*redis.Client, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга Redis URL: %w", err)
	}

	client := redis.NewClient(opt)

	// Проверяем подключение
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("ошибка подключения к Redis: %w", err)
	}

	return client, nil
}

// NewService создает новый сервис кэширования
func NewService(client *redis.Client, ttl time.Duration) *Service {
	return &Service{
		client: client,
		ttl:    ttl,
	}
}

// Get получает значение из кэша
func (s *Service) Get(key string) (interface{}, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	val, err := s.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, false
		}
		return nil, false
	}

	var result interface{}
	if err := json.Unmarshal([]byte(val), &result); err != nil {
		return val, true
	}

	return result, true
}

// Set устанавливает значение в кэш
func (s *Service) Set(key string, value interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("ошибка сериализации: %w", err)
	}

	return s.client.Set(ctx, key, data, s.ttl).Err()
}

// Delete удаляет ключ из кэша
func (s *Service) Delete(key string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	return s.client.Del(ctx, key).Err()
}

// Clear очищает весь кэш
func (s *Service) Clear() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.client.FlushDB(ctx).Err()
}

// Ping проверяет подключение к Redis
func (s *Service) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	return s.client.Ping(ctx).Err()
}

// GetStats возвращает статистику кэша
func (s *Service) GetStats() Stats {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	// Получаем статистику Redis
	var stats Stats

	// Получаем количество ключей
	keys, err := s.client.DBSize(ctx).Result()
	if err == nil {
		stats.KeysCount = keys
	}

	// Получаем использование памяти
	memory, err := s.client.Info(ctx, "memory").Result()
	if err == nil {
		// Простой парсинг used_memory
		if len(memory) > 0 {
			// В реальном проекте здесь был бы более сложный парсинг
			stats.MemoryUsage = 0
		}
	}

	return stats
}

// Close закрывает соединение с Redis
func (s *Service) Close() error {
	return s.client.Close()
}
