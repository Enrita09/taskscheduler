package main

import (
	"context"
	"go-project/handlers"
	"go-project/logging"
	"go-project/middleware"
	"go-project/models"
	"go-project/scheduler"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize logger
	logging.InitLogger()

	// Initialize database
	db, err := models.InitDB("goqueue.db")
	if err != nil {
		logging.Logger.Fatalf("Failed to connect to database: %v", err)
	}
	// Create users table if not exists
	if err := models.CreateUsersTable(db); err != nil {
		logging.Logger.Fatalf("Failed to create users table: %v", err)
	}

	// Initialize scheduler with 10 workers
	scheduler.InitScheduler(10)

	router := gin.Default()

	// Add rate limiting middleware (e.g., 10 reqs per 10s)
	router.Use(middleware.RateLimiterMiddleware(10, 10*time.Second))

	// Serve static files
	router.Static("/static", "./static")

	// Load HTML templates
	router.LoadHTMLGlob("templates/*.html")

	// Pass db to handlers via context or global (for now, set as global)
	handlers.SetDB(db)

	// Routes
	router.GET("/", handlers.RequireAuth(handlers.DashboardHandler))
	router.GET("/submit", handlers.RequireAuth(handlers.SubmitPageHandler))

	// API routes
	api := router.Group("/api")
	{
		api.POST("/submit-order", handlers.SubmitOrderHandler)
		api.POST("/flash-sale", handlers.FlashSaleHandler)
		api.POST("/clear-jobs", handlers.ClearJobsHandler)
		api.GET("/stats", handlers.GetStatsHandler)
		api.GET("/jobs/recent", handlers.GetRecentJobsHandler)
	}

	// Auth routes
	router.GET("/login", handlers.LoginPageHandler)
	router.POST("/login", handlers.LoginHandler)
	router.GET("/register", handlers.RegisterPageHandler)
	router.POST("/register", handlers.RegisterHandler)
	router.GET("/logout", handlers.LogoutHandler)

	// Concurrency Testing Routes (for testing & demonstration)
	router.GET("/concurrency-test", handlers.ConcurrencyTestPageHandler)
	api.GET("/load-test", handlers.RunLoadTestHandler)
	api.GET("/load-test/results", handlers.GetLoadTestResultsHandler)
	api.GET("/load-test/status", handlers.GetLoadTestStatusHandler)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	// Initializing the server in a goroutine so that
	// it won't block the graceful shutdown handling below
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logging.Logger.Fatalf("listen: %s\n", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with
	// a timeout of 5 seconds.
	quit := make(chan os.Signal, 1)
	// kill (no param) default send syscanll.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is syscall. SIGKILL but can"t be catch, so don't need add it
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logging.Logger.Println("Shutdown Server ...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logging.Logger.Fatal("Server Shutdown:", err)
	}
	// catching ctx.Done(). timeout of 5 seconds.
	<-ctx.Done()
	logging.Logger.Println("timeout of 5 seconds.")

	logging.Logger.Println("Server exiting")
}
