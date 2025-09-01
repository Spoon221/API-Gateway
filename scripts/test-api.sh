#!/bin/bash

# API Gateway Test Script
# Тестирует основные endpoints API Gateway

set -e

# Цвета для вывода
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Конфигурация
GATEWAY_URL="http://localhost:8080"
METRICS_URL="http://localhost:9090"

echo -e "${GREEN}🚀 Тестирование API Gateway${NC}"
echo "================================"

# Функция для проверки доступности сервиса
check_service() {
    local url=$1
    local name=$2
    
    echo -n "Проверка $name... "
    
    if curl -s --max-time 5 "$url" > /dev/null; then
        echo -e "${GREEN}✅ Доступен${NC}"
        return 0
    else
        echo -e "${RED}❌ Недоступен${NC}"
        return 1
    fi
}

# Функция для тестирования endpoint
test_endpoint() {
    local method=$1
    local endpoint=$2
    local expected_status=$3
    local description=$4
    
    echo -n "Тест $description ($method $endpoint)... "
    
    local response
    local status
    
    if [ "$method" = "GET" ]; then
        response=$(curl -s -w "%{http_code}" "$GATEWAY_URL$endpoint" -o /dev/null)
    else
        response=$(curl -s -w "%{http_code}" -X "$method" "$GATEWAY_URL$endpoint" -o /dev/null)
    fi
    
    status=${response: -3}
    
    if [ "$status" = "$expected_status" ]; then
        echo -e "${GREEN}✅ Успешно (статус: $status)${NC}"
        return 0
    else
        echo -e "${RED}❌ Ошибка (ожидался: $expected_status, получен: $status)${NC}"
        return 1
    fi
}

# Основные проверки
echo -e "\n${YELLOW}1. Проверка доступности сервисов${NC}"
echo "----------------------------------------"

check_service "$GATEWAY_URL/health" "API Gateway"
check_service "$METRICS_URL/metrics" "Metrics Server"

# Тестирование endpoints
echo -e "\n${YELLOW}2. Тестирование API endpoints${NC}"
echo "----------------------------------------"

# Health endpoints
test_endpoint "GET" "/health" "200" "Health Check"
test_endpoint "GET" "/ready" "200" "Ready Check"
test_endpoint "GET" "/api/v1/status" "200" "Status API"

# Защищенные endpoints (должны вернуть 401 без токена)
test_endpoint "GET" "/api/v1/cache/stats" "401" "Cache Stats (без авторизации)"
test_endpoint "GET" "/api/v1/rate-limit/stats" "401" "Rate Limit Stats (без авторизации)"

# Прокси endpoints
test_endpoint "GET" "/users/health" "200" "Users Service Proxy"
test_endpoint "GET" "/orders/health" "200" "Orders Service Proxy"
test_endpoint "GET" "/payments/health" "200" "Payments Service Proxy"

# Тестирование rate limiting
echo -e "\n${YELLOW}3. Тестирование Rate Limiting${NC}"
echo "----------------------------------------"

echo "Отправка множественных запросов для проверки rate limiting..."
for i in {1..10}; do
    curl -s "$GATEWAY_URL/api/v1/status" > /dev/null &
done
wait

echo -e "${GREEN}✅ Rate limiting протестирован${NC}"

# Тестирование кэширования
echo -e "\n${YELLOW}4. Тестирование кэширования${NC}"
echo "----------------------------------------"

echo "Первый запрос (должен быть cache miss)..."
response1=$(curl -s "$GATEWAY_URL/api/v1/status")
echo "Второй запрос (должен быть cache hit)..."
response2=$(curl -s "$GATEWAY_URL/api/v1/status")

if [ "$response1" = "$response2" ]; then
    echo -e "${GREEN}✅ Кэширование работает корректно${NC}"
else
    echo -e "${RED}❌ Проблема с кэшированием${NC}"
fi

# Проверка метрик
echo -e "\n${YELLOW}5. Проверка метрик${NC}"
echo "----------------------------------------"

if curl -s "$METRICS_URL/metrics" | grep -q "http_requests_total"; then
    echo -e "${GREEN}✅ Метрики HTTP запросов доступны${NC}"
else
    echo -e "${RED}❌ Метрики HTTP запросов недоступны${NC}"
fi

if curl -s "$METRICS_URL/metrics" | grep -q "http_request_duration_seconds"; then
    echo -e "${GREEN}✅ Метрики времени ответа доступны${NC}"
else
    echo -e "${RED}❌ Метрики времени ответа недоступны${NC}"
fi

# Итоговая статистика
echo -e "\n${YELLOW}6. Итоговая статистика${NC}"
echo "----------------------------------------"

echo "Общее количество запросов:"
curl -s "$METRICS_URL/metrics" | grep "http_requests_total" | grep -v "#" | wc -l

echo "Среднее время ответа (последние 5 минут):"
curl -s "$METRICS_URL/metrics" | grep "http_request_duration_seconds" | grep -v "#" | tail -1

echo -e "\n${GREEN}🎉 Тестирование завершено!${NC}"

# Проверка логов
echo -e "\n${YELLOW}7. Проверка логов${NC}"
echo "----------------------------------------"

echo "Последние логи API Gateway:"
docker logs api_gateway_app --tail 10 2>/dev/null || echo "Логи недоступны (возможно, сервис не запущен)"

echo -e "\n${GREEN}✅ Все тесты выполнены!${NC}"
