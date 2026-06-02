package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mjmichael73/go-acl-pattern/internal/acl/adapter"
	"github.com/mjmichael73/go-acl-pattern/internal/acl/facade"
	"github.com/mjmichael73/go-acl-pattern/internal/acl/translator"
	"github.com/mjmichael73/go-acl-pattern/internal/api/handler"
	"github.com/mjmichael73/go-acl-pattern/internal/api/middleware"
	"github.com/mjmichael73/go-acl-pattern/internal/application/service"
	"github.com/mjmichael73/go-acl-pattern/internal/infrastructure/legacy"
	"github.com/mjmichael73/go-acl-pattern/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--health-check" {
		runHealthCheck()
		return
	}

	// Initialize logger
	if err := logger.Initialize("info"); err != nil {
		panic(fmt.Sprintf("failed to initialize logger: %v", err))
	}
	defer logger.Get().Sync()

	logger.Info("Starting Order Management Service with Anti-Corruption Layer")

	// ─── Start the Legacy ERP Simulator ────────────────────────────────────
	// In production, this would be the actual legacy system at its configured URL
	simulator := legacy.NewSimulatorServer()
	go func() {
		logger.Info("Starting Legacy ERP Simulator", zap.String("addr", ":9090"))
		if err := simulator.Start(":9090"); err != nil {
			logger.Error("Legacy ERP simulator failed", zap.Error(err))
		}
	}()

	// Give the simulator a moment to start
	time.Sleep(500 * time.Millisecond)

	// ─── Wire Up Dependencies (Dependency Injection) ────────────────────────
	// Notice the layered construction: Client → Facade → Translator → Adapter → Service → Handler

	// Infrastructure: Legacy ERP HTTP Client
	legacyClient := legacy.NewClient(legacy.ClientConfig{
		BaseURL: getEnv("LEGACY_ERP_URL", "http://localhost:9090"),
		Timeout: 10 * time.Second,
		APIKey:  getEnv("LEGACY_ERP_API_KEY", "legacy-secret-key"),
	})

	// ACL Layer: Facade
	erpFacade := facade.NewLegacyERPFacade(legacyClient)

	// ACL Layer: Translator
	orderTranslator := translator.NewOrderTranslator()

	// ACL Layer: Adapter (implements domain's Repository interface)
	orderAdapter := adapter.NewERPOrderAdapter(erpFacade, orderTranslator)

	// Application Layer: Service
	orderService := service.NewOrderService(orderAdapter)

	// API Layer: Handler
	orderHandler := handler.NewOrderHandler(orderService)

	// ─── Set Up HTTP Router ─────────────────────────────────────────────────
	gin.SetMode(getEnv("GIN_MODE", "debug"))
	router := gin.New()

	// Global middleware
	router.Use(middleware.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS())

	// Health check (no versioning needed)
	router.GET("/health", handler.HealthCheck)
	router.GET("/ready", handler.HealthCheck)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		orders := v1.Group("/orders")
		{
			orders.GET("/:order_no", orderHandler.GetOrder)
			orders.POST("", orderHandler.CreateOrder)
		}

		customers := v1.Group("/customers")
		{
			customers.GET("/:customer_id/orders", orderHandler.GetOrdersByCustomer)
		}
	}

	// ─── Start HTTP Server with Graceful Shutdown ───────────────────────────
	port := getEnv("SERVER_PORT", "8080")
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Order Management Service started",
			zap.String("port", port),
			zap.String("legacy_erp_url", getEnv("LEGACY_ERP_URL", "http://localhost:9090")),
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server failed to start", zap.Error(err))
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server shutdown complete")
}

// runHealthCheck probes the running server's /health endpoint (used by Docker).
func runHealthCheck() {
	port := getEnv("SERVER_PORT", "8080")
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%s/health", port))
	if err != nil {
		os.Exit(1)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		os.Exit(1)
	}
	os.Exit(0)
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
