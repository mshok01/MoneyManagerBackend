package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	log "github.com/sirupsen/logrus"

	"github.com/moneymanager/moneymanager-backend/handlers"
	authMiddleware "github.com/moneymanager/moneymanager-backend/middleware"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Info("No .env file found")
	} else {
		log.Info("Env loaded")
	}
}

func main() {
	fmt.Println("MoneyManager Backend Starting...")

	// Echo instance
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.POST, echo.PUT, echo.DELETE},
	}))

	// Root route
	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "MoneyManager Backend API")
	})

	// API v1 routes
	v1 := e.Group("/api/v1")

	// Users routes
	users := v1.Group("/users")
	users.GET("/ping", handlers.UsersPing)

	// Accounts routes
	accounts := v1.Group("/accounts")
	accounts.GET("/ping", handlers.AccountsPing)

	// Devices routes
	devices := v1.Group("/devices")
	devices.GET("/ping", handlers.DevicesPing)

	// Categories routes
	categories := v1.Group("/categories")
	categories.GET("/ping", handlers.CategoriesPing)
	categories.POST("", handlers.CreateCategory, authMiddleware.APIKeyAuth)

	// Payment Sources routes
	paymentSources := v1.Group("/paymentSources")
	paymentSources.GET("/ping", handlers.PaymentSourcesPing)

	// Transactions routes
	transactions := v1.Group("/transactions")
	transactions.GET("/ping", handlers.TransactionsPing)

	// Start server
	PORT := os.Getenv("PORT")
	if PORT == "" {
		PORT = "8080"
	}

	log.Infof("Server starting on port %s", PORT)
	e.Logger.Fatal(e.Start(":" + PORT))
}
