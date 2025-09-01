# API Gateway Makefile
.PHONY: help build run test clean docker-build docker-run docker-stop docker-clean lint format deps deps-update dev check install-tools info db-migrate release logs stop-all

# Переменные
APP_NAME = api-gateway
DOCKER_IMAGE = api-gateway
DOCKER_TAG = latest
GO_FILES = $(shell find . -name "*.go" -type f)
DOCKER_COMPOSE_FILE = docker-compose.yml

# Цвета для вывода
GREEN = \033[0;32m
YELLOW = \033[1;33m
RED = \033[0;31m
NC = \033[0m # No Color

# Помощь
help: ## Показать справку по командам
	@echo "$(GREEN)🚀 API Gateway - Доступные команды:$(NC)"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'

# Сборка
build: ## Сборка приложения для текущей ОС
	@echo "$(GREEN)🔨 Сборка приложения...$(NC)"
	go build -o bin/$(APP_NAME) .

build-linux: ## Сборка для Linux
	@echo "$(GREEN)🔨 Сборка для Linux...$(NC)"
	GOOS=linux GOARCH=amd64 go build -o bin/$(APP_NAME)-linux .

build-windows: ## Сборка для Windows
	@echo "$(GREEN)🔨 Сборка для Windows...$(NC)"
	GOOS=windows GOARCH=amd64 go build -o bin/$(APP_NAME)-windows.exe .

build-mac: ## Сборка для macOS
	@echo "$(GREEN)🔨 Сборка для macOS...$(NC)"
	GOOS=darwin GOARCH=amd64 go build -o bin/$(APP_NAME)-mac .

# Запуск
run: ## Запуск приложения локально
	@echo "$(GREEN)🚀 Запуск приложения...$(NC)"
	go run main.go

run-docker: ## Запуск через Docker Compose
	@echo "$(GREEN)🐳 Запуск через Docker Compose...$(NC)"
	docker-compose -f $(DOCKER_COMPOSE_FILE) up -d

# Тестирование
test: ## Запуск unit тестов
	@echo "$(GREEN)🧪 Запуск unit тестов...$(NC)"
	go test -v ./...

test-coverage: ## Запуск тестов с coverage
	@echo "$(GREEN)🧪 Запуск тестов с coverage...$(NC)"
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)📊 Coverage report: coverage.html$(NC)"

test-integration: ## Запуск integration тестов
	@echo "$(GREEN)🧪 Запуск integration тестов...$(NC)"
	go test -tags=integration -v ./...

# Очистка
clean: ## Очистка build артефактов
	@echo "$(GREEN)🧹 Очистка...$(NC)"
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean

# Docker команды
docker-build: ## Сборка Docker образа
	@echo "$(GREEN)🐳 Сборка Docker образа...$(NC)"
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

docker-run: ## Запуск Docker контейнера
	@echo "$(GREEN)🐳 Запуск Docker контейнера...$(NC)"
	docker run -d -p 8080:8080 -p 9090:9090 --name $(APP_NAME) $(DOCKER_IMAGE):$(DOCKER_TAG)

docker-stop: ## Остановка Docker контейнера
	@echo "$(YELLOW)🛑 Остановка Docker контейнера...$(NC)"
	docker stop $(APP_NAME) || true
	docker rm $(APP_NAME) || true

docker-clean: ## Очистка Docker образов и контейнеров
	@echo "$(YELLOW)🧹 Очистка Docker...$(NC)"
	docker stop $(APP_NAME) || true
	docker rm $(APP_NAME) || true
	docker rmi $(DOCKER_IMAGE):$(DOCKER_TAG) || true

# Качество кода
lint: ## Проверка кода линтером
	@echo "$(GREEN)🔍 Проверка кода линтером...$(NC)"
	golangci-lint run

format: ## Форматирование кода
	@echo "$(GREEN)✨ Форматирование кода...$(NC)"
	go fmt ./...
	gofmt -s -w $(GO_FILES)

# Зависимости
deps: ## Установка зависимостей
	@echo "$(GREEN)📦 Установка зависимостей...$(NC)"
	go mod download

deps-update: ## Обновление зависимостей
	@echo "$(GREEN)📦 Обновление зависимостей...$(NC)"
	go get -u ./...
	go mod tidy

# Разработка
dev: ## Запуск в режиме разработки (требует air)
	@echo "$(GREEN)🔄 Запуск в режиме разработки...$(NC)"
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "$(RED)❌ Air не установлен. Установите: go install github.com/cosmtrek/air@latest$(NC)"; \
	fi

# Проверки
check: ## Проверка кода и зависимостей
	@echo "$(GREEN)🔍 Проверка кода...$(NC)"
	go mod verify
	go vet ./...
	go fmt -d ./

# Установка инструментов
install-tools: ## Установка инструментов разработки
	@echo "$(GREEN)🛠️ Установка инструментов...$(NC)"
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/giltene/wrk2@latest

# Информация
info: ## Информация о проекте
	@echo "$(GREEN)📋 Информация о проекте:$(NC)"
	@echo "  Имя: $(APP_NAME)"
	@echo "  Go версия: $(shell go version)"
	@echo "  Go модуль: $(shell go list -m)"
	@echo "  Docker Compose: $(shell docker-compose --version 2>/dev/null || echo 'Не установлен')"

# База данных
db-migrate: ## Запуск миграций (если есть)
	@echo "$(YELLOW)⚠️ Миграции не требуются для этого проекта$(NC)"

# Релиз
release: ## Создание релиза
	@echo "$(GREEN)🚀 Создание релиза...$(NC)"
	@echo "$(YELLOW)Версия: $(shell git describe --tags --always --dirty)$(NC)"
	@echo "$(YELLOW)Коммит: $(shell git rev-parse HEAD)$(NC)"
	@echo "$(YELLOW)Дата: $(shell date -u +"%Y-%m-%d %H:%M:%S UTC")$(NC)"

# Логи
logs: ## Просмотр логов Docker Compose
	@echo "$(GREEN)📋 Просмотр логов...$(NC)"
	docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f

# Остановка всех сервисов
stop-all: ## Остановка всех сервисов
	@echo "$(YELLOW)🛑 Остановка всех сервисов...$(NC)"
	docker-compose -f $(DOCKER_COMPOSE_FILE) down
	docker stop $(shell docker ps -q --filter "name=$(APP_NAME)") 2>/dev/null || true

# Дополнительные команды
health-check: ## Проверка здоровья сервисов
	@echo "$(GREEN)🏥 Проверка здоровья сервисов...$(NC)"
	@echo "API Gateway:"
	@curl -s http://localhost:8080/health || echo "$(RED)❌ Недоступен$(NC)"
	@echo "Metrics:"
	@curl -s http://localhost:9090/metrics | head -5 || echo "$(RED)❌ Недоступен$(NC)"
	@echo "Redis:"
	@docker exec api_gateway_redis redis-cli ping 2>/dev/null || echo "$(RED)❌ Недоступен$(NC)"

load-test: ## Load тестирование (требует wrk2)
	@echo "$(GREEN)📊 Load тестирование...$(NC)"
	@if command -v wrk > /dev/null; then \
		wrk -t12 -c400 -d30s http://localhost:8080/api/v1/status; \
	else \
		echo "$(RED)❌ wrk2 не установлен. Установите: go install github.com/giltene/wrk2@latest$(NC)"; \
	fi

benchmark: ## Бенчмарк тестирование
	@echo "$(GREEN)📊 Бенчмарк тестирование...$(NC)"
	go test -bench=. -benchmem ./...

# Команды по умолчанию
.DEFAULT_GOAL := help
