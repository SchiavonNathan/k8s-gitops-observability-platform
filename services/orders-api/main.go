package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type OrderRequest struct {
	Item   string  `json:"item"`
	Amount float64 `json:"amount"`
}

type PaymentResponse struct {
	PaymentID string `json:"payment_id"`
	Status    string `json:"status"`
	HandledBy string `json:"handled_by"`
}

type Order struct {
	ID             string          `json:"id"`
	Item           string          `json:"item"`
	Amount         float64         `json:"amount"`
	Status         string          `json:"status"`
	HandledByPod   string          `json:"handled_by_pod"`
	Payment        PaymentResponse `json:"payment"`
	CreatedAt      string          `json:"created_at"`
}

type Server struct {
	logger             *slog.Logger
	paymentsServiceURL string
	paymentAPIKey      string
	hostname           string
	httpClient         *http.Client

	mu     sync.RWMutex
	orders []Order

	requestsTotal atomic.Uint64
	ordersCreated atomic.Uint64
	ordersFailed  atomic.Uint64
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	port := getEnv("PORT", "8080")
	paymentsURL := getEnv("PAYMENTS_SERVICE_URL", "http://payments-service:8000")
	paymentAPIKey := getEnv("PAYMENT_API_KEY", "dev-secret-key")
	hostname, _ := os.Hostname()

	srv := &Server{
		logger:             logger,
		paymentsServiceURL: paymentsURL,
		paymentAPIKey:      paymentAPIKey,
		hostname:           hostname,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		orders: make([]Order, 0),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", srv.handleHealthz)
	mux.HandleFunc("GET /readyz", srv.handleReadyz)
	mux.HandleFunc("GET /metrics", srv.handleMetrics)
	mux.HandleFunc("GET /orders", srv.handleListOrders)
	mux.HandleFunc("POST /orders", srv.handleCreateOrder)

	httpServer := &http.Server{
		Addr:         ":" + port,
		Handler:      srv.withMetrics(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	// Start server in background
	go func() {
		logger.Info("starting orders-api",
			"port", port,
			"pod", hostname,
			"payments_service_url", paymentsURL,
		)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown on SIGTERM/SIGINT (important when Kubernetes terminates a Pod)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	sig := <-stop

	logger.Info("shutting down gracefully", "signal", sig.String(), "pod", hostname)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("forced shutdown", "error", err)
	}
	logger.Info("orders-api stopped")
}

func (s *Server) withMetrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requestsTotal.Add(1)
		start := time.Now()
		next.ServeHTTP(w, r)
		s.logger.Info("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"duration_ms", time.Since(start).Milliseconds(),
			"pod", s.hostname,
		)
	})
}

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "alive",
		"pod":    s.hostname,
	})
}

func (s *Server) handleReadyz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ready",
		"pod":    s.hostname,
	})
}

func (s *Server) handleMetrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	fmt.Fprintf(w, "# HELP orders_api_http_requests_total Total HTTP requests handled by orders-api.\n")
	fmt.Fprintf(w, "# TYPE orders_api_http_requests_total counter\n")
	fmt.Fprintf(w, "orders_api_http_requests_total %d\n", s.requestsTotal.Load())
	fmt.Fprintf(w, "# HELP orders_created_total Total orders successfully created.\n")
	fmt.Fprintf(w, "# TYPE orders_created_total counter\n")
	fmt.Fprintf(w, "orders_created_total %d\n", s.ordersCreated.Load())
	fmt.Fprintf(w, "# HELP orders_failed_total Total orders that failed payment.\n")
	fmt.Fprintf(w, "# TYPE orders_failed_total counter\n")
	fmt.Fprintf(w, "orders_failed_total %d\n", s.ordersFailed.Load())
}

func (s *Server) handleListOrders(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"pod":    s.hostname,
		"count":  len(s.orders),
		"orders": s.orders,
	})
}

func (s *Server) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	var req OrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Item == "" || req.Amount <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid payload: require non-empty 'item' and positive 'amount'",
		})
		return
	}

	paymentPayload, _ := json.Marshal(map[string]any{
		"item":   req.Item,
		"amount": req.Amount,
	})

	payReq, err := http.NewRequestWithContext(
		r.Context(),
		http.MethodPost,
		s.paymentsServiceURL+"/payments/charge",
		bytes.NewReader(paymentPayload),
	)
	if err != nil {
		s.ordersFailed.Add(1)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to build payment request"})
		return
	}
	payReq.Header.Set("Content-Type", "application/json")
	payReq.Header.Set("X-API-Key", s.paymentAPIKey)

	resp, err := s.httpClient.Do(payReq)
	if err != nil {
		s.ordersFailed.Add(1)
		s.logger.Error("payments-service unreachable", "error", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "payments-service unreachable"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		s.ordersFailed.Add(1)
		writeJSON(w, http.StatusBadGateway, map[string]string{
			"error": fmt.Sprintf("payments-service returned status %d", resp.StatusCode),
		})
		return
	}

	var payResp PaymentResponse
	if err := json.NewDecoder(resp.Body).Decode(&payResp); err != nil {
		s.ordersFailed.Add(1)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "invalid response from payments-service"})
		return
	}

	order := Order{
		ID:           fmt.Sprintf("ord-%d", time.Now().UnixNano()),
		Item:         req.Item,
		Amount:       req.Amount,
		Status:       "confirmed",
		HandledByPod: s.hostname,
		Payment:      payResp,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
	}

	s.mu.Lock()
	s.orders = append(s.orders, order)
	s.mu.Unlock()
	s.ordersCreated.Add(1)

	writeJSON(w, http.StatusCreated, order)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
