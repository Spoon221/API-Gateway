package metrics

import (
	"fmt"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Server сервер метрик Prometheus
type Server struct {
	port int
}

// NewServer создает новый сервер метрик
func NewServer(port int) *Server {
	return &Server{
		port: port,
	}
}

// Start запускает сервер метрик
func (s *Server) Start() error {
	http.Handle("/metrics", promhttp.Handler())

	addr := fmt.Sprintf(":%d", s.port)
	return http.ListenAndServe(addr, nil)
}
