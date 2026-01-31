package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/farinchan/kopeta-backend/config"
	_ "github.com/farinchan/kopeta-backend/docs"
	"github.com/farinchan/kopeta-backend/internal/handler"
	"github.com/farinchan/kopeta-backend/internal/repository"
	"github.com/farinchan/kopeta-backend/internal/router"
	"github.com/farinchan/kopeta-backend/internal/usecase"
	"github.com/farinchan/kopeta-backend/pkg/database"
	"github.com/farinchan/kopeta-backend/pkg/logger"
	"github.com/farinchan/kopeta-backend/pkg/utils"
	"github.com/farinchan/kopeta-backend/pkg/validator"
)

// @title Kopeta POS API
// @version 1.0
// @description A RESTful API for Point of Sale System with Go Clean Architecture

// @contact.name API Support
// @contact.email support@kopeta.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Initialize logger
	logger.InitLogger(true)
	logger.Info("Starting Kopeta POS API...")

	// Load configuration
	cfg, err := config.LoadConfig(".env")
	if err != nil {
		logger.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger with config
	logger.InitLogger(cfg.App.Debug)

	// Register custom validator
	validator.RegisterGinValidator()

	// Connect to database
	db, err := database.NewDatabase(&cfg.Database)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Connect to Redis
	redis, err := database.NewRedisClient(&cfg.Redis)
	if err != nil {
		logger.Warnf("Failed to connect to Redis: %v", err)
		// Continue without Redis, it's optional
	} else {
		defer redis.Close()
	}

	// Initialize Validator
	v := validator.NewValidator()

	// Initialize JWT Manager
	jwtManager := utils.NewJWTManager(cfg.JWT.Secret, cfg.JWT.ExpireHours)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db.DB)
	businessRepo := repository.NewBusinessRepository(db.DB)
	outletRepo := repository.NewOutletRepository(db.DB)
	outletStaffRepo := repository.NewOutletStaffRepository(db.DB)
	productRepo := repository.NewProductRepository(db.DB)
	productCategoryRepo := repository.NewProductCategoryRepository(db.DB)
	customerRepo := repository.NewCustomerRepository(db.DB)
	saleRepo := repository.NewSaleRepository(db.DB)
	saleItemRepo := repository.NewSaleItemRepository(db.DB)
	saleCouponRepo := repository.NewSaleCouponRepository(db.DB)
	paymentMethodRepo := repository.NewPaymentMethodRepository(db.DB)
	tableRepo := repository.NewTableRepository(db.DB)
	couponRepo := repository.NewCouponRepository(db.DB)

	// Initialize use cases
	userUseCase := usecase.NewUserUseCase(userRepo, jwtManager)
	businessUseCase := usecase.NewBusinessUseCase(businessRepo)
	outletUseCase := usecase.NewOutletUseCase(outletRepo, businessRepo)
	outletStaffUseCase := usecase.NewOutletStaffUseCase(outletStaffRepo, outletRepo, jwtManager)
	productUseCase := usecase.NewProductUseCase(productRepo, productCategoryRepo, businessRepo)
	productCategoryUseCase := usecase.NewProductCategoryUseCase(productCategoryRepo, businessRepo)
	customerUseCase := usecase.NewCustomerUseCase(customerRepo, businessRepo)
	saleUseCase := usecase.NewSaleUseCase(saleRepo, saleItemRepo, saleCouponRepo, productRepo, couponRepo, tableRepo)
	couponUseCase := usecase.NewCouponUseCase(couponRepo)
	paymentMethodUseCase := usecase.NewPaymentMethodUseCase(paymentMethodRepo)
	tableUseCase := usecase.NewTableUseCase(tableRepo)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userUseCase)
	healthHandler := handler.NewHealthHandler()
	businessHandler := handler.NewBusinessHandler(businessUseCase, v)
	outletHandler := handler.NewOutletHandler(outletUseCase, v)
	outletStaffHandler := handler.NewOutletStaffHandler(outletStaffUseCase, v)
	productHandler := handler.NewProductHandler(productUseCase, v)
	productCategoryHandler := handler.NewProductCategoryHandler(productCategoryUseCase, v)
	customerHandler := handler.NewCustomerHandler(customerUseCase, v)
	saleHandler := handler.NewSaleHandler(saleUseCase, v)
	couponHandler := handler.NewCouponHandler(couponUseCase, v)
	paymentMethodHandler := handler.NewPaymentMethodHandler(paymentMethodUseCase, v)
	tableHandler := handler.NewTableHandler(tableUseCase, v)

	// Initialize router
	r := router.NewRouter(
		userHandler,
		healthHandler,
		businessHandler,
		outletHandler,
		outletStaffHandler,
		productHandler,
		productCategoryHandler,
		customerHandler,
		saleHandler,
		couponHandler,
		paymentMethodHandler,
		tableHandler,
		jwtManager,
		cfg.App.Debug,
	)
	engine := r.SetupRoutes()

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + cfg.App.Port,
		Handler:      engine,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logger.Infof("Server is running on port %s", cfg.App.Port)
		logger.Infof("Swagger documentation available at http://localhost:%s/swagger/index.html", cfg.App.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Fatalf("Server forced to shutdown: %v", err)
	}

	logger.Info("Server exited properly")
}
