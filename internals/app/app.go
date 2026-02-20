package app

import (
	"goApp/config"
	db "goApp/internals/database"
	"goApp/internals/email"
	"goApp/internals/health"
	"goApp/internals/middleware"
	"goApp/internals/modules/account"
	auth "goApp/internals/modules/auth"
	"goApp/internals/modules/profile"
	"goApp/internals/modules/transaction"
	"goApp/internals/server"
	"goApp/internals/storage"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type App struct {
	Server      *server.Server
	DB          *db.PostgresDB
	TLSCertFile string
	TLSKeyFile  string
}

func NewApp() *App {
	config.LoadEnv()
	port := config.GetEnv("PORT", "8050")
	jwtSecret := config.GetEnv("JWT_SECRET", "your-secret-key")
	encryptionKey := config.GetEnv("ENCRYPTION_KEY", "your-32-byte-encryption-key-here")
	smtpHost := config.GetEnv("SMTP_HOST", "smtp.gmail.com")
	smtpPort := config.GetEnv("SMTP_PORT", "587")
	smtpEmail := config.GetEnv("SMTP_EMAIL", "")
	smtpPassword := config.GetEnv("SMTP_PASSWORD", "")
	baseURL := config.GetEnv("BASE_URL", "http://localhost:8080")
	tlsCertFile := config.GetEnv("TLS_CERT_FILE", "")
	tlsKeyFile := config.GetEnv("TLS_KEY_FILE", "")

	// Initialize DB from DATABASE_URL
	pg := db.NewPostgresDB()

	// Auto migrate tables
	pg.DB.AutoMigrate(&auth.NewUser{}, &auth.VerificationToken{}, &profile.Profile{}, &account.Account{}, &storage.Upload{}, &transaction.Transaction{})

	// Create server
	srv := server.NewServer(":" + port)

	// ===== SHARED EMAIL SERVICE =====
	emailSvc := email.NewService(smtpHost, smtpPort, smtpEmail, smtpPassword)

	// ===== AUTH MODULE WIRING =====
	authRepo := auth.NewRepository(pg.DB)
	authEmailService := auth.NewEmailService(emailSvc)
	authService := auth.NewService(pg.DB, authRepo, authEmailService, jwtSecret, baseURL)
	authHandler := auth.NewHandler(authService)

	// ===== PROFILE MODULE WIRING =====
	profileRepo := profile.NewRepository(pg.DB)
	storageSvc := storage.NewService(pg.DB)
	profileService := profile.NewService(pg.DB, profileRepo, encryptionKey, storageSvc)
	profileHandler := profile.NewHandler(profileService)

	// ===== ACCOUNT MODULE WIRING =====
	accountRepo := account.NewRepository(pg.DB)
	profileAdapter := account.NewProfileAdapter(pg.DB)
	accountService := account.NewService(pg.DB, accountRepo, profileAdapter)
	accountHandler := account.NewHandler(accountService)

	// ===== TRANSACTION MODULE WIRING =====
	transactionRepo := transaction.NewRepository(pg.DB)
	accountAdapter := transaction.NewAccountAdapter(pg.DB)
	transactionService := transaction.NewService(pg.DB, transactionRepo, accountAdapter)
	transactionHandler := transaction.NewHandler(transactionService)

	// Register public routes
	srv.RegisterRoutes([]server.Route{
		{Method: "GET", Pattern: "/health", Handler: health.HandlerGin()},
		{Method: "POST", Pattern: "/v1/auth/register", Handler: authHandler.Register},
		{Method: "POST", Pattern: "/v1/auth/login", Handler: authHandler.Login},
		{Method: "POST", Pattern: "/v1/auth/verify-email", Handler: authHandler.VerifyEmail},
		{Method: "GET", Pattern: "/v1/auth/verify-email", Handler: authHandler.VerifyEmailGET},
	})

	// Create auth middleware
	authMiddleware := middleware.AuthMiddleware(jwtSecret)

	// Register protected routes (require authentication)
	protectedGroup := srv.Engine.Group("/v1")
	protectedGroup.Use(authMiddleware)
	{
		protectedGroup.GET("/profile", profileHandler.GetProfile)
		protectedGroup.PUT("/profile", profileHandler.UpdateProfile)
		protectedGroup.POST("/profile/upload", profileHandler.UploadDocument)
		protectedGroup.POST("/account", accountHandler.CreateAccount)
		protectedGroup.GET("/account", accountHandler.GetUserAccounts)
		protectedGroup.POST("/transaction/deposit", transactionHandler.Deposit)
		protectedGroup.POST("/transaction/withdraw", transactionHandler.Withdraw)
		protectedGroup.POST("/transaction/transfer", transactionHandler.Transfer)
		protectedGroup.GET("/transaction/history", transactionHandler.GetTransactionHistory)
	}

	// Swagger route
	srv.Engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return &App{
		Server:      srv,
		DB:          pg,
		TLSCertFile: tlsCertFile,
		TLSKeyFile:  tlsKeyFile,
	}
}

func (a *App) Run() error {
	// Use TLS if cert and key files are provided (production)
	if a.TLSCertFile != "" && a.TLSKeyFile != "" {
		return a.Server.RunTLS(a.TLSCertFile, a.TLSKeyFile)
	}
	// Otherwise run without TLS (development)
	return a.Server.Run()
}
