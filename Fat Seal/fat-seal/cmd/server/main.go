package main

import (
	"database/sql"
	"log"

	"fat-seal/internal/config"
	"fat-seal/internal/report"
	"fat-seal/internal/scheduler"
	"fat-seal/internal/species"
	"fat-seal/internal/transaction"
	"fat-seal/internal/user"
	"fat-seal/pkg/middleware"

	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"
)

func main() {
	// Load config
	cfg := config.Load()

	// Connect to DB
	db, err := sql.Open("postgres", cfg.DBUrl)
	if err != nil {
		log.Fatalf("Failed to connect DB: %v", err)
	}
	defer db.Close()

	// Echo instance
	e := echo.New()

	// =============================
	// Public Routes (no auth required)
	// =============================
	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)
	userHandler.RegisterRoutes(e) // /register, /login are PUBLIC

	// =============================
	// Protected Routes (require JWT)
	// =============================
	authGroup := e.Group("")
	authGroup.Use(middleware.JWTMiddleware)

	// Transactions
	txRepo := transaction.NewRepository(db)
	txService := transaction.NewService(txRepo)
	txHandler := transaction.NewHandler(txService)
	txHandler.RegisterRoutes(authGroup)

	// Species
	speciesRepo := species.NewRepository(db)
	speciesService := species.NewService(speciesRepo)
	speciesHandler := species.NewHandler(speciesService)
	speciesHandler.RegisterRoutes(authGroup)

	// Reports
	reportRepo := report.NewRepository(db)
	reportService := report.NewService(reportRepo)
	reportHandler := report.NewHandler(reportService)
	reportHandler.RegisterRoutes(authGroup)

	// =============================
	// Scheduler
	// =============================
	s := scheduler.NewScheduler()
	s.ScheduleBackup()
	s.Start()
	defer s.Stop()

	// Root endpoint
	e.GET("/", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"message": "🌊 Fat Seal Ocean Ecosystem API is running!"})
	})

	// Run server
	log.Printf("Server running at port %s", cfg.Port)
	e.Logger.Fatal(e.Start(":" + cfg.Port))
}
