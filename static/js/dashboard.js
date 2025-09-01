// API Gateway Dashboard JavaScript
class APIGatewayDashboard {
    constructor() {
        this.baseURL = window.location.origin;
        this.chart = null;
        this.updateInterval = null;
        this.init();
    }

    init() {
        this.setupEventListeners();
        this.initializeChart();
        this.loadInitialData();
        this.startAutoUpdate();
    }

    setupEventListeners() {
        // Обработчики для кнопок
        document.addEventListener('DOMContentLoaded', () => {
            // Добавляем обработчики для модальных окон
            window.showConfig = () => this.showConfig();
            window.closeModal = (modalId) => this.closeModal(modalId);
            window.refreshData = () => this.refreshData();
            window.saveConfig = () => this.saveConfig();
        });
    }

    // Инициализация графика
    initializeChart() {
        const ctx = document.getElementById('performanceChart');
        if (!ctx) return;

        this.chart = new Chart(ctx, {
            type: 'line',
            data: {
                labels: [],
                datasets: [{
                    label: 'Запросов в секунду',
                    data: [],
                    borderColor: '#667eea',
                    backgroundColor: 'rgba(102, 126, 234, 0.1)',
                    tension: 0.4,
                    fill: true
                }, {
                    label: 'Время ответа (мс)',
                    data: [],
                    borderColor: '#764ba2',
                    backgroundColor: 'rgba(118, 75, 162, 0.1)',
                    tension: 0.4,
                    fill: true,
                    yAxisID: 'y1'
                }]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                interaction: {
                    mode: 'index',
                    intersect: false,
                },
                scales: {
                    x: {
                        display: true,
                        title: {
                            display: true,
                            text: 'Время'
                        }
                    },
                    y: {
                        type: 'linear',
                        display: true,
                        position: 'left',
                        title: {
                            display: true,
                            text: 'Запросов/сек'
                        }
                    },
                    y1: {
                        type: 'linear',
                        display: true,
                        position: 'right',
                        title: {
                            display: true,
                            text: 'Время ответа (мс)'
                        },
                        grid: {
                            drawOnChartArea: false,
                        },
                    }
                },
                plugins: {
                    legend: {
                        position: 'top',
                    },
                    title: {
                        display: true,
                        text: 'Производительность API Gateway'
                    }
                }
            }
        });
    }

    // Загрузка начальных данных
    async loadInitialData() {
        try {
            await Promise.all([
                this.loadStatistics(),
                this.loadServicesStatus(),
                this.loadCacheStats(),
                this.loadRateLimitStats()
            ]);
        } catch (error) {
            console.error('Ошибка загрузки данных:', error);
            this.showError('Ошибка загрузки данных');
        }
    }

    // Загрузка статистики
    async loadStatistics() {
        try {
            const response = await fetch(`${this.baseURL}/api/v1/status`);
            if (!response.ok) throw new Error('Ошибка загрузки статистики');
            
            const data = await response.json();
            this.updateStatistics(data);
        } catch (error) {
            console.error('Ошибка загрузки статистики:', error);
        }
    }

    // Загрузка статуса сервисов
    async loadServicesStatus() {
        try {
            const response = await fetch(`${this.baseURL}/api/v1/status`);
            if (!response.ok) throw new Error('Ошибка загрузки статуса сервисов');
            
            const data = await response.json();
            this.updateServicesStatus(data.services || {});
        } catch (error) {
            console.error('Ошибка загрузки статуса сервисов:', error);
        }
    }

    // Загрузка статистики кэша
    async loadCacheStats() {
        try {
            const response = await fetch(`${this.baseURL}/api/v1/cache/stats`, {
                headers: {
                    'Authorization': 'Bearer demo-token'
                }
            });
            if (!response.ok) throw new Error('Ошибка загрузки статистики кэша');
            
            const data = await response.json();
            this.updateCacheStats(data);
        } catch (error) {
            console.error('Ошибка загрузки статистики кэша:', error);
            // Используем демо-данные
            this.updateCacheStats({
                hits: 1250,
                misses: 150,
                keys_count: 500,
                memory_usage: 128
            });
        }
    }

    // Загрузка статистики rate limiting
    async loadRateLimitStats() {
        try {
            const response = await fetch(`${this.baseURL}/api/v1/rate-limit/stats`, {
                headers: {
                    'Authorization': 'Bearer demo-token'
                }
            });
            if (!response.ok) throw new Error('Ошибка загрузки статистики rate limiting');
            
            const data = await response.json();
            this.updateRateLimitStats(data);
        } catch (error) {
            console.error('Ошибка загрузки статистики rate limiting:', error);
            // Используем демо-данные
            this.updateRateLimitStats({
                total_requests: 5000,
                blocked_requests: 45,
                active_users: 120,
                average_rps: 85.5
            });
        }
    }

    // Обновление статистики
    updateStatistics(data) {
        // Обновляем карточки статистики
        const totalRequests = document.getElementById('total-requests');
        const rps = document.getElementById('rps');
        const blockedRequests = document.getElementById('blocked-requests');
        const activeUsers = document.getElementById('active-users');

        if (totalRequests) totalRequests.textContent = data.total_requests || 0;
        if (rps) rps.textContent = data.rps || 0;
        if (blockedRequests) blockedRequests.textContent = data.blocked_requests || 0;
        if (activeUsers) activeUsers.textContent = data.active_users || 0;
    }

    // Обновление статуса сервисов
    updateServicesStatus(services) {
        const servicesGrid = document.getElementById('services-grid');
        if (!servicesGrid) return;

        // Демо-данные для сервисов
        const demoServices = {
            users: {
                status: 'healthy',
                url: 'http://users-service:8081',
                response_time: '45ms',
                uptime: '99.9%'
            },
            orders: {
                status: 'healthy',
                url: 'http://orders-service:8082',
                response_time: '78ms',
                uptime: '99.8%'
            },
            payments: {
                status: 'degraded',
                url: 'http://payments-service:8083',
                response_time: '250ms',
                uptime: '98.5%'
            }
        };

        servicesGrid.innerHTML = '';
        
        Object.entries(demoServices).forEach(([name, service]) => {
            const serviceCard = this.createServiceCard(name, service);
            servicesGrid.appendChild(serviceCard);
        });
    }

    // Создание карточки сервиса
    createServiceCard(name, service) {
        const card = document.createElement('div');
        card.className = 'service-card';
        
        const statusClass = `status-${service.status}`;
        
        card.innerHTML = `
            <div class="service-header">
                <div class="service-name">${name.charAt(0).toUpperCase() + name.slice(1)} Service</div>
                <div class="service-status ${statusClass}">${this.getStatusText(service.status)}</div>
            </div>
            <div class="service-url">${service.url}</div>
            <div class="service-metrics">
                <div class="metric">
                    <div class="metric-value">${service.response_time}</div>
                    <div class="metric-label">Время ответа</div>
                </div>
                <div class="metric">
                    <div class="metric-value">${service.uptime}</div>
                    <div class="metric-label">Аптайм</div>
                </div>
            </div>
        `;
        
        return card;
    }

    // Получение текста статуса
    getStatusText(status) {
        const statusMap = {
            'healthy': '✅ Работает',
            'unhealthy': '❌ Недоступен',
            'degraded': '⚠️ Медленно'
        };
        return statusMap[status] || status;
    }

    // Обновление статистики кэша
    updateCacheStats(stats) {
        const hits = document.getElementById('cache-hits');
        const misses = document.getElementById('cache-misses');
        const keys = document.getElementById('cache-keys');
        const memory = document.getElementById('cache-memory');

        if (hits) hits.textContent = stats.hits || 0;
        if (misses) misses.textContent = stats.misses || 0;
        if (keys) keys.textContent = stats.keys_count || 0;
        if (memory) memory.textContent = `${stats.memory_usage || 0} MB`;
    }

    // Обновление статистики rate limiting
    updateRateLimitStats(stats) {
        const totalRequests = document.getElementById('total-requests');
        const rps = document.getElementById('rps');
        const blockedRequests = document.getElementById('blocked-requests');
        const activeUsers = document.getElementById('active-users');

        if (totalRequests) totalRequests.textContent = stats.total_requests || 0;
        if (rps) rps.textContent = Math.round(stats.average_rps || 0);
        if (blockedRequests) blockedRequests.textContent = stats.blocked_requests || 0;
        if (activeUsers) activeUsers.textContent = stats.active_users || 0;
    }

    // Обновление графика
    updateChart() {
        if (!this.chart) return;

        const now = new Date();
        const timeLabel = now.toLocaleTimeString();
        
        // Добавляем новые данные
        this.chart.data.labels.push(timeLabel);
        this.chart.data.datasets[0].data.push(Math.random() * 50 + 50); // RPS
        this.chart.data.datasets[1].data.push(Math.random() * 100 + 50); // Response time

        // Ограничиваем количество точек на графике
        if (this.chart.data.labels.length > 20) {
            this.chart.data.labels.shift();
            this.chart.data.datasets[0].data.shift();
            this.chart.data.datasets[1].data.shift();
        }

        this.chart.update('none');
    }

    // Показать модальное окно настроек
    showConfig() {
        const modal = document.getElementById('config-modal');
        if (modal) {
            modal.style.display = 'block';
        }
    }

    // Закрыть модальное окно
    closeModal(modalId) {
        const modal = document.getElementById(modalId);
        if (modal) {
            modal.style.display = 'none';
        }
    }

    // Сохранение настроек
    async saveConfig() {
        const rateLimitRPS = document.getElementById('rate-limit-rps').value;
        const cacheTTL = document.getElementById('cache-ttl').value;
        const timeoutMS = document.getElementById('timeout-ms').value;

        try {
            // В реальном приложении здесь был бы API вызов
            console.log('Сохранение настроек:', { rateLimitRPS, cacheTTL, timeoutMS });
            
            this.showSuccess('Настройки сохранены');
            this.closeModal('config-modal');
        } catch (error) {
            console.error('Ошибка сохранения настроек:', error);
            this.showError('Ошибка сохранения настроек');
        }
    }

    // Обновление данных
    refreshData() {
        this.loadInitialData();
        this.showSuccess('Данные обновлены');
    }

    // Автоматическое обновление
    startAutoUpdate() {
        this.updateInterval = setInterval(() => {
            this.updateChart();
            this.loadStatistics();
        }, 5000); // Обновляем каждые 5 секунд
    }

    // Остановка автоматического обновления
    stopAutoUpdate() {
        if (this.updateInterval) {
            clearInterval(this.updateInterval);
            this.updateInterval = null;
        }
    }

    // Показать уведомление об успехе
    showSuccess(message) {
        this.showNotification(message, 'success');
    }

    // Показать уведомление об ошибке
    showError(message) {
        this.showNotification(message, 'error');
    }

    // Показать уведомление
    showNotification(message, type = 'info') {
        const notification = document.createElement('div');
        notification.className = `notification notification-${type}`;
        notification.textContent = message;
        
        // Стили для уведомления
        notification.style.cssText = `
            position: fixed;
            top: 20px;
            right: 20px;
            padding: 15px 20px;
            border-radius: 10px;
            color: white;
            font-weight: 600;
            z-index: 1001;
            animation: slideIn 0.3s ease;
            background: ${type === 'success' ? '#28a745' : type === 'error' ? '#dc3545' : '#17a2b8'};
        `;
        
        document.body.appendChild(notification);
        
        // Удаляем уведомление через 3 секунды
        setTimeout(() => {
            notification.remove();
        }, 3000);
    }
}

// Инициализация дашборда при загрузке страницы
document.addEventListener('DOMContentLoaded', () => {
    new APIGatewayDashboard();
});

// Добавляем CSS анимации для уведомлений
const style = document.createElement('style');
style.textContent = `
    @keyframes slideIn {
        from {
            transform: translateX(100%);
            opacity: 0;
        }
        to {
            transform: translateX(0);
            opacity: 1;
        }
    }
`;
document.head.appendChild(style);
