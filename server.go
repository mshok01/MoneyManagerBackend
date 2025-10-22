package main

import (
	"fmt"
	"net/http"
	"os"
	"path"
	"runtime"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	log "github.com/sirupsen/logrus"

	"github.com/moneymanager/moneymanager-backend/firebase_utils"
	"github.com/moneymanager/moneymanager-backend/handlers"
	authMiddleware "github.com/moneymanager/moneymanager-backend/middleware"
	"github.com/moneymanager/moneymanager-backend/mmdb"
	"github.com/moneymanager/moneymanager-backend/utils"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Info("No .env file found")
	} else {
		log.Info("Env loaded")
	}

	LOG_LEVEL := os.Getenv("LOG_LEVEL")

	switch LOG_LEVEL {
	case "TRACE":
		log.SetLevel(log.TraceLevel)
	case "DEBUG":
		log.SetLevel(log.DebugLevel)
	case "INFO":
		log.SetLevel(log.InfoLevel)
	case "WARN":
		log.SetLevel(log.WarnLevel)
	case "ERROR":
		log.SetLevel(log.ErrorLevel)
	case "FATAL":
		log.SetLevel(log.FatalLevel)
	case "PANIC":
		log.SetLevel(log.PanicLevel)
	default:
		log.SetLevel(log.InfoLevel)
	}

	// Log as JSON instead of the default ASCII formatter.
	log.SetFormatter(&log.JSONFormatter{
		PrettyPrint: false,
		CallerPrettyfier: func(f *runtime.Frame) (string, string) {
			filename := path.Base(f.File)
			return "", filename + ":" + strconv.Itoa(f.Line)
		},
	})
	log.SetReportCaller(true)
}

func main() {
	fmt.Println("MoneyManager Backend Starting...")

	// Initialize database
	log.Info("Initializing database...")
	mmdb.Init()
	log.Info("Database initialized successfully")

	// Initialize Firebase auth middleware
	log.Info("Initializing Firebase auth middleware...")
	app, err := firebase_utils.InitFirebase()
	if err != nil {
		log.Fatalf("Failed to initialize Firebase: %v", err)
	}
	err = authMiddleware.Initialize(app)
	if err != nil {
		log.Fatalf("Failed to initialize auth middleware: %v", err)
	}
	log.Info("Firebase auth middleware initialized successfully")

	// Echo instance
	e := echo.New()

	// Register custom validator
	e.Validator = utils.NewCustomValidator()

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

	// Auth routes (public - no authentication required)
	auth := v1.Group("/auth")
	auth.GET("/ping", handlers.AuthPing)
	auth.POST("/register", handlers.AnonymousAuth)
	auth.GET("/remove-user/:firebaseUID", handlers.RemoveUserDetailsFromFirebase)
	auth.POST("/link-account", handlers.LinkNewGoogleAccount)
	// auth.POST("/merge-anonymous", handlers.MergeAnonymousAccount)
	auth.POST("/link-existing-account", handlers.LinkExistingGoogleAccount)

	// Users routes
	users := v1.Group("/users")
	users.GET("/ping", handlers.UsersPing)
	users.POST("", handlers.CreateUser, authMiddleware.APIKeyAuth)
	users.GET("/:id", handlers.GetUser, authMiddleware.APIKeyAuth)
	users.PUT("/:id", handlers.UpdateUser, authMiddleware.APIKeyAuth)
	users.DELETE("/:id", handlers.DeleteUser, authMiddleware.APIKeyAuth)
	users.PATCH("/:id/name", handlers.UpdateUserName, authMiddleware.APIKeyAuth)
	users.PATCH("/:id/email", handlers.UpdateUserEmail, authMiddleware.APIKeyAuth)
	users.PATCH("/:id/profilePic", handlers.UpdateUserProfilePic, authMiddleware.APIKeyAuth)
	users.PATCH("/:id/currency", handlers.UpdateUserCurrency, authMiddleware.APIKeyAuth)
	users.PATCH("/:id/firebaseUID", handlers.UpdateUserFirebaseUID, authMiddleware.APIKeyAuth)

	// Accounts routes
	accounts := v1.Group("/accounts")
	accounts.GET("/ping", handlers.AccountsPing)
	accounts.GET("/:id", handlers.GetAccount, authMiddleware.JWTAuth)
	accounts.POST("", handlers.CreateAccount, authMiddleware.APIKeyAuth)
	accounts.PUT("/:id", handlers.UpdateAccount, authMiddleware.APIKeyAuth)
	accounts.DELETE("/:id", handlers.DeleteAccount, authMiddleware.APIKeyAuth)
	accounts.PATCH("/:id/pic", handlers.UpdateAccountPic, authMiddleware.APIKeyAuth)
	accounts.PATCH("/:id/name", handlers.UpdateAccountName, authMiddleware.APIKeyAuth)
	accounts.PATCH("/:id/description", handlers.UpdateAccountDescription, authMiddleware.APIKeyAuth)
	accounts.POST("/:id/members", handlers.AddMember, authMiddleware.APIKeyAuth)
	accounts.POST("/:id/admins", handlers.AddAdmin, authMiddleware.APIKeyAuth)
	accounts.DELETE("/:id/members/:userId", handlers.RemoveMember, authMiddleware.APIKeyAuth)
	accounts.DELETE("/:id/admins/:userId", handlers.RemoveAdmin, authMiddleware.APIKeyAuth)
	accounts.DELETE("/:id/exit", handlers.ExitAccount, authMiddleware.APIKeyAuth)
	accounts.PATCH("/:id/currency", handlers.UpdateAccountCurrency, authMiddleware.APIKeyAuth)

	// Devices routes
	devices := v1.Group("/devices")
	devices.GET("/ping", handlers.DevicesPing)
	devices.GET("/:id", handlers.GetDevice, authMiddleware.JWTAuth)
	devices.POST("", handlers.AddDevice, authMiddleware.APIKeyAuth)
	devices.PUT("/:id", handlers.UpdateDevice, authMiddleware.APIKeyAuth)
	devices.DELETE("/:id", handlers.DeleteDevice, authMiddleware.APIKeyAuth)
	devices.PATCH("/:id/version", handlers.UpdateVersionAndBuildNumber, authMiddleware.APIKeyAuth)
	devices.PATCH("/:id/fcmToken", handlers.UpdateFCMToken, authMiddleware.APIKeyAuth)
	devices.PATCH("/:id/langCode", handlers.UpdateLangCode, authMiddleware.APIKeyAuth)
	devices.PATCH("/:id/details", handlers.UpdateDeviceDetails, authMiddleware.APIKeyAuth)
	devices.PATCH("/:id/country", handlers.UpdateCountryDetails, authMiddleware.APIKeyAuth)
	devices.PATCH("/:id/lastOpenedAt", handlers.UpdateLastOpenedAt, authMiddleware.APIKeyAuth)

	// Categories routes
	categories := v1.Group("/categories")
	categories.GET("/ping", handlers.CategoriesPing)
	categories.GET("/default", handlers.GetDefaultCategories, authMiddleware.APIKeyAuth)
	categories.GET("", handlers.GetCategories, authMiddleware.JWTAuth)
	categories.POST("", handlers.CreateCategory, authMiddleware.JWTAuth)
	categories.POST("/bulk", handlers.BulkCreateCategories, authMiddleware.APIKeyAuth)
	categories.PUT("/:id", handlers.UpdateCategory, authMiddleware.JWTAuth)
	categories.DELETE("/:id", handlers.DeleteCategory, authMiddleware.JWTAuth)
	categories.PATCH("/:id/name", handlers.UpdateCategoryName, authMiddleware.JWTAuth)
	categories.PATCH("/:id/description", handlers.UpdateCategoryDescription, authMiddleware.JWTAuth)
	categories.PATCH("/:id/icon", handlers.UpdateCategoryIcon, authMiddleware.JWTAuth)
	categories.PATCH("/:id/color", handlers.UpdateCategoryColor, authMiddleware.JWTAuth)
	categories.PATCH("/:id/accessTo", handlers.UpdateCategoryAccessTo, authMiddleware.JWTAuth)

	// Payment Sources routes
	paymentSources := v1.Group("/paymentSources")
	paymentSources.GET("/ping", handlers.PaymentSourcesPing)
	paymentSources.GET("/default", handlers.GetDefaultPaymentSources, authMiddleware.APIKeyAuth)
	paymentSources.GET("", handlers.GetUserPaymentSources, authMiddleware.JWTAuth)
	paymentSources.POST("", handlers.CreatePaymentSource, authMiddleware.JWTAuth)
	paymentSources.POST("/bulk", handlers.BulkCreatePaymentSources, authMiddleware.JWTAuth)
	paymentSources.PUT("/:id", handlers.UpdatePaymentSource, authMiddleware.JWTAuth)
	paymentSources.DELETE("/:id", handlers.DeletePaymentSource, authMiddleware.JWTAuth)
	paymentSources.PATCH("/:id/name", handlers.UpdatePaymentSourceName, authMiddleware.JWTAuth)
	paymentSources.PATCH("/:id/description", handlers.UpdatePaymentSourceDescription, authMiddleware.JWTAuth)
	paymentSources.PATCH("/:id/icon", handlers.UpdatePaymentSourceIcon, authMiddleware.JWTAuth)
	paymentSources.PATCH("/:id/color", handlers.UpdatePaymentSourceColor, authMiddleware.JWTAuth)
	paymentSources.PATCH("/:id/accessTo", handlers.UpdatePaymentSourceAccessTo, authMiddleware.JWTAuth)

	// Transactions routes
	transactions := v1.Group("/transactions")
	transactions.GET("/ping", handlers.TransactionsPing)
	transactions.GET("", handlers.GetUserTransactions, authMiddleware.JWTAuth)
	transactions.GET("/:id", handlers.GetTransaction, authMiddleware.JWTAuth)
	transactions.POST("/by-account-timestamp", handlers.GetTransactionsByAccountAndTimestamp, authMiddleware.JWTAuth)
	transactions.POST("", handlers.AddTransaction, authMiddleware.JWTAuth)
	transactions.PUT("/:id", handlers.UpdateTransaction, authMiddleware.JWTAuth)
	transactions.DELETE("/:id", handlers.DeleteTransaction, authMiddleware.JWTAuth)
	transactions.PATCH("/:id/categoryId", handlers.UpdateCategoryId, authMiddleware.JWTAuth)
	transactions.PATCH("/:id/amount", handlers.UpdateAmount, authMiddleware.JWTAuth)
	transactions.PATCH("/:id/description", handlers.UpdateDescription, authMiddleware.JWTAuth)
	transactions.PATCH("/:id/type", handlers.UpdateType, authMiddleware.JWTAuth)
	transactions.PATCH("/:id/transactionDate", handlers.UpdateTransactionDate, authMiddleware.JWTAuth)

	// Start server
	PORT := os.Getenv("PORT")
	if PORT == "" {
		PORT = "8080"
	}

	log.Infof("Server starting on port %s", PORT)
	e.Logger.Fatal(e.Start(":" + PORT))
}
