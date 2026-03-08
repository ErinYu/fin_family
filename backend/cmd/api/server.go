package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/finfamily/backend/cmd/api/handlers"
	"github.com/finfamily/backend/internal/budget"
	"github.com/finfamily/backend/internal/ledger"
	"github.com/finfamily/backend/internal/transaction"
	"github.com/finfamily/backend/internal/user"
	"github.com/finfamily/backend/internal/ws"
	"github.com/finfamily/backend/pkg/config"
	"github.com/finfamily/backend/pkg/database"
	"github.com/finfamily/backend/pkg/middleware"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg := config.Load()

	// Connect to database
	if err := database.Connect(cfg); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Run migrations
	if err := database.Migrate(database.GetConnection()); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Host + ":" + cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer redisClient.Close()

	// Initialize WebSocket Hub
	wshub := ws.NewHub(redisClient)
	go wshub.Run()

	// Initialize repositories
	userRepo := user.NewPostgresRepository(database.GetConnection())
	ledgerRepo := ledger.NewPostgresRepository(database.GetConnection())
	txnRepo := transaction.NewPostgresRepository(database.GetConnection())
	budgetRepo := budget.NewPostgresRepository(database.GetConnection())

	// Initialize services
	userService := user.NewService(userRepo, cfg)
	ledgerService := ledger.NewService(ledgerRepo)
	txnService := transaction.NewService(txnRepo)
	budgetService := budget.NewService(budgetRepo)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userService)
	ledgerHandler := handlers.NewLedgerHandler(ledgerService)
	txnHandler := handlers.NewTransactionHandler(txnService)
	budgetHandler := handlers.NewBudgetHandler(budgetService)

	// Setup Gin
	if cfg.Server.GinMode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.ErrorHandler())
	r.Use(middleware.CORSMiddleware(cfg.CORS.AllowedOrigins))

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Public routes
	public := r.Group("/api/v1")
	{
		public.POST("/register", userHandler.Register)
		public.POST("/login", userHandler.Login)
	}

	// Protected routes
	protected := r.Group("/api/v1")
	protected.Use(middleware.AuthMiddleware(userService))
	{
		// User routes
		protected.GET("/users/me", userHandler.GetMe)
		protected.PUT("/users/me", userHandler.UpdateMe)
		protected.GET("/users/:id", userHandler.GetUser)

		// Ledger routes
		protected.POST("/ledgers", ledgerHandler.CreateLedger)
		protected.GET("/ledgers", ledgerHandler.GetMyLedgers)
		protected.GET("/ledgers/:id", ledgerHandler.GetLedger)
		protected.PUT("/ledgers/:id", ledgerHandler.UpdateLedger)
		protected.DELETE("/ledgers/:id", ledgerHandler.DeleteLedger)
		protected.POST("/ledgers/:id/invite", ledgerHandler.GenerateInviteCode)
		protected.POST("/ledgers/join", ledgerHandler.AcceptInviteCode)
		protected.GET("/ledgers/:id/members", ledgerHandler.GetMembers)
		protected.DELETE("/ledgers/:id/members/:userId", ledgerHandler.RemoveMember)

		// Transaction routes
		protected.POST("/transactions", txnHandler.CreateTransaction)
		protected.GET("/transactions", txnHandler.ListTransactions)
		protected.GET("/transactions/:id", txnHandler.GetTransaction)
		protected.PUT("/transactions/:id", txnHandler.UpdateTransaction)
		protected.DELETE("/transactions/:id", txnHandler.DeleteTransaction)

		// Recurring transaction routes
		protected.POST("/recurring", txnHandler.CreateRecurring)
		protected.GET("/recurring", txnHandler.ListRecurring)
		protected.DELETE("/recurring/:id", txnHandler.DeleteRecurring)

		// Budget routes
		protected.POST("/budgets", budgetHandler.CreateBudget)
		protected.GET("/budgets", budgetHandler.ListBudgets)
		protected.GET("/budgets/:id", budgetHandler.GetBudget)
		protected.PUT("/budgets/:id", budgetHandler.UpdateBudget)
		protected.DELETE("/budgets/:id", budgetHandler.DeleteBudget)

		// WebSocket
		protected.GET("/ws", wshub.HandleWebSocket)
	}

	// Start server
	srv := &http.Server{
		Addr:    cfg.Server.Host + ":" + cfg.Server.Port,
		Handler: r,
	}

	go func() {
		log.Printf("Server starting on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
