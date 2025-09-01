package proxy

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"api-gateway/internal/config"
	"api-gateway/internal/logger"
)

// Service сервис проксирования
type Service struct {
	upstreamServices map[string]config.UpstreamService
	logger           logger.Logger
	httpClient       *http.Client
}

// Response ответ от upstream сервиса
type Response struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// HealthStatus статус здоровья сервиса
type HealthStatus struct {
	Status       string        `json:"status"`
	Timestamp    time.Time     `json:"timestamp"`
	ResponseTime time.Duration `json:"response_time"`
	Error        string        `json:"error,omitempty"`
}

// NewService создает новый сервис проксирования
func NewService(upstreamServices map[string]config.UpstreamService, log logger.Logger) *Service {
	// Создаем HTTP клиент с настройками
	client := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	return &Service{
		upstreamServices: upstreamServices,
		logger:           log,
		httpClient:       client,
	}
}

// ForwardRequest проксирует запрос к upstream сервису
func (s *Service) ForwardRequest(req *http.Request, serviceName string, path string) (*Response, error) {
	serviceConfig, exists := s.upstreamServices[serviceName]
	if !exists {
		return nil, fmt.Errorf("сервис %s не найден", serviceName)
	}

	// Формируем URL для upstream сервиса
	upstreamURL := serviceConfig.URL + path
	if req.URL.RawQuery != "" {
		upstreamURL += "?" + req.URL.RawQuery
	}

	// Создаем новый запрос
	proxyReq, err := http.NewRequest(req.Method, upstreamURL, req.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания запроса: %w", err)
	}

	// Копируем заголовки
	for key, values := range req.Header {
		for _, value := range values {
			proxyReq.Header.Add(key, value)
		}
	}

	// Устанавливаем таймаут
	ctx, cancel := context.WithTimeout(context.Background(), serviceConfig.Timeout)
	defer cancel()
	proxyReq = proxyReq.WithContext(ctx)

	// Выполняем запрос
	start := time.Now()
	resp, err := s.httpClient.Do(proxyReq)
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer resp.Body.Close()

	responseTime := time.Since(start)

	// Читаем тело ответа
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения ответа: %w", err)
	}

	// Логируем запрос
	s.logger.Infof("Проксирован запрос %s %s -> %s (статус: %d, время: %v)",
		req.Method, path, upstreamURL, resp.StatusCode, responseTime)

	return &Response{
		StatusCode: resp.StatusCode,
		Header:     resp.Header,
		Body:       body,
	}, nil
}

// CheckHealth проверяет здоровье upstream сервиса
func (s *Service) CheckHealth(serviceName string, healthURL string) *HealthStatus {
	start := time.Now()

	// Создаем контекст с таймаутом
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Создаем запрос
	req, err := http.NewRequestWithContext(ctx, "GET", healthURL, nil)
	if err != nil {
		return &HealthStatus{
			Status:    "error",
			Timestamp: time.Now(),
			Error:     fmt.Sprintf("Ошибка создания запроса: %v", err),
		}
	}

	// Выполняем запрос
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return &HealthStatus{
			Status:       "unhealthy",
			Timestamp:    time.Now(),
			ResponseTime: time.Since(start),
			Error:        fmt.Sprintf("Ошибка подключения: %v", err),
		}
	}
	defer resp.Body.Close()

	responseTime := time.Since(start)

	// Определяем статус по HTTP коду
	var status string
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		status = "healthy"
	case resp.StatusCode >= 400 && resp.StatusCode < 500:
		status = "unhealthy"
	default:
		status = "degraded"
	}

	return &HealthStatus{
		Status:       status,
		Timestamp:    time.Now(),
		ResponseTime: responseTime,
	}
}

// GetUpstreamServices возвращает список upstream сервисов
func (s *Service) GetUpstreamServices() map[string]config.UpstreamService {
	return s.upstreamServices
}

// UpdateUpstreamService обновляет конфигурацию upstream сервиса
func (s *Service) UpdateUpstreamService(serviceName string, config config.UpstreamService) {
	s.upstreamServices[serviceName] = config
	s.logger.Infof("Обновлена конфигурация сервиса %s", serviceName)
}

// RemoveUpstreamService удаляет upstream сервис
func (s *Service) RemoveUpstreamService(serviceName string) {
	delete(s.upstreamServices, serviceName)
	s.logger.Infof("Удален сервис %s", serviceName)
}
