package router

import (
	"github.com/farinchan/kopeta-backend/internal/handler"
	"github.com/farinchan/kopeta-backend/internal/middleware"
	"github.com/farinchan/kopeta-backend/pkg/utils"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Router holds all route configurations
type Router struct {
	engine *gin.Engine

	// Handlers
	userHandler            *handler.UserHandler
	healthHandler          *handler.HealthHandler
	businessHandler        *handler.BusinessHandler
	outletHandler          *handler.OutletHandler
	outletStaffHandler     *handler.OutletStaffHandler
	productHandler         *handler.ProductHandler
	productCategoryHandler *handler.ProductCategoryHandler
	customerHandler        *handler.CustomerHandler
	saleHandler            *handler.SaleHandler
	couponHandler          *handler.CouponHandler
	paymentMethodHandler   *handler.PaymentMethodHandler
	tableHandler           *handler.TableHandler

	jwtManager *utils.JWTManager
}

// NewRouter creates a new router instance
func NewRouter(
	userHandler *handler.UserHandler,
	healthHandler *handler.HealthHandler,
	businessHandler *handler.BusinessHandler,
	outletHandler *handler.OutletHandler,
	outletStaffHandler *handler.OutletStaffHandler,
	productHandler *handler.ProductHandler,
	productCategoryHandler *handler.ProductCategoryHandler,
	customerHandler *handler.CustomerHandler,
	saleHandler *handler.SaleHandler,
	couponHandler *handler.CouponHandler,
	paymentMethodHandler *handler.PaymentMethodHandler,
	tableHandler *handler.TableHandler,
	jwtManager *utils.JWTManager,
	debug bool,
) *Router {
	if debug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()

	return &Router{
		engine:                 engine,
		userHandler:            userHandler,
		healthHandler:          healthHandler,
		businessHandler:        businessHandler,
		outletHandler:          outletHandler,
		outletStaffHandler:     outletStaffHandler,
		productHandler:         productHandler,
		productCategoryHandler: productCategoryHandler,
		customerHandler:        customerHandler,
		saleHandler:            saleHandler,
		couponHandler:          couponHandler,
		paymentMethodHandler:   paymentMethodHandler,
		tableHandler:           tableHandler,
		jwtManager:             jwtManager,
	}
}

// SetupRoutes sets up all routes
func (r *Router) SetupRoutes() *gin.Engine {
	// Global middleware
	r.engine.Use(middleware.RecoveryMiddleware())
	r.engine.Use(middleware.LoggerMiddleware())
	r.engine.Use(middleware.CORSMiddleware())

	// Health check routes
	r.engine.GET("/health", r.healthHandler.Health)
	r.engine.GET("/ready", r.healthHandler.Ready)

	// Swagger documentation
	r.engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1 routes
	v1 := r.engine.Group("/api/v1")
	{
		// Auth routes (public)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", r.userHandler.Register)
			auth.POST("/login", r.userHandler.Login)
		}

		// Outlet Staff auth (public)
		v1.POST("/outlet-staff/login", r.outletStaffHandler.Login)

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(r.jwtManager))
		{
			// User routes
			users := protected.Group("/users")
			{
				users.GET("/me", r.userHandler.GetCurrentUser)
				users.GET("", r.userHandler.GetUsers)
				users.GET("/:id", r.userHandler.GetUser)
				users.PUT("/:id", r.userHandler.UpdateUser)
				users.DELETE("/:id", r.userHandler.DeleteUser)
			}

			// Business routes
			businesses := protected.Group("/businesses")
			{
				businesses.POST("", r.businessHandler.Create)
				businesses.GET("", r.businessHandler.GetAll)
				businesses.GET("/:id", r.businessHandler.GetByID)
				businesses.PUT("/:id", r.businessHandler.Update)
				businesses.DELETE("/:id", r.businessHandler.Delete)
			}

			// Outlet routes
			outlets := protected.Group("/outlets")
			{
				outlets.POST("", r.outletHandler.Create)
				outlets.GET("", r.outletHandler.GetByBusinessID)
				outlets.GET("/:id", r.outletHandler.GetByID)
				outlets.PUT("/:id", r.outletHandler.Update)
				outlets.DELETE("/:id", r.outletHandler.Delete)
			}

			// Outlet Staff routes
			outletStaff := protected.Group("/outlet-staff")
			{
				outletStaff.POST("", r.outletStaffHandler.Create)
				outletStaff.GET("", r.outletStaffHandler.GetByOutletID)
				outletStaff.GET("/:id", r.outletStaffHandler.GetByID)
				outletStaff.PUT("/:id", r.outletStaffHandler.Update)
				outletStaff.DELETE("/:id", r.outletStaffHandler.Delete)
			}

			// Product Category routes
			categories := protected.Group("/product-categories")
			{
				categories.POST("", r.productCategoryHandler.Create)
				categories.GET("", r.productCategoryHandler.GetByBusinessID)
				categories.GET("/:id", r.productCategoryHandler.GetByID)
				categories.PUT("/:id", r.productCategoryHandler.Update)
				categories.DELETE("/:id", r.productCategoryHandler.Delete)
			}

			// Product routes
			products := protected.Group("/products")
			{
				products.POST("", r.productHandler.Create)
				products.GET("", r.productHandler.GetByBusinessID)
				products.GET("/search", r.productHandler.Search)
				products.GET("/:id", r.productHandler.GetByID)
				products.PUT("/:id", r.productHandler.Update)
				products.DELETE("/:id", r.productHandler.Delete)
			}

			// Customer routes
			customers := protected.Group("/customers")
			{
				customers.POST("", r.customerHandler.Create)
				customers.GET("", r.customerHandler.GetByBusinessID)
				customers.GET("/search", r.customerHandler.Search)
				customers.GET("/:id", r.customerHandler.GetByID)
				customers.PUT("/:id", r.customerHandler.Update)
				customers.DELETE("/:id", r.customerHandler.Delete)
			}

			// Payment Method routes
			paymentMethods := protected.Group("/payment-methods")
			{
				paymentMethods.POST("", r.paymentMethodHandler.Create)
				paymentMethods.GET("", r.paymentMethodHandler.GetByOutletID)
				paymentMethods.GET("/:id", r.paymentMethodHandler.GetByID)
				paymentMethods.PUT("/:id", r.paymentMethodHandler.Update)
				paymentMethods.DELETE("/:id", r.paymentMethodHandler.Delete)
			}

			// Table routes
			tables := protected.Group("/tables")
			{
				tables.POST("", r.tableHandler.Create)
				tables.GET("", r.tableHandler.GetByOutletID)
				tables.GET("/available", r.tableHandler.GetAvailable)
				tables.GET("/:id", r.tableHandler.GetByID)
				tables.PUT("/:id", r.tableHandler.Update)
				tables.PATCH("/:id/status", r.tableHandler.UpdateStatus)
				tables.DELETE("/:id", r.tableHandler.Delete)
			}

			// Coupon routes
			coupons := protected.Group("/coupons")
			{
				coupons.POST("", r.couponHandler.Create)
				coupons.GET("", r.couponHandler.GetByOutletID)
				coupons.GET("/active", r.couponHandler.GetActive)
				coupons.POST("/validate", r.couponHandler.Validate)
				coupons.GET("/:id", r.couponHandler.GetByID)
				coupons.PUT("/:id", r.couponHandler.Update)
				coupons.DELETE("/:id", r.couponHandler.Delete)
			}

			// Sale routes
			sales := protected.Group("/sales")
			{
				sales.POST("", r.saleHandler.Create)
				sales.GET("", r.saleHandler.GetByOutletID)
				sales.GET("/summary", r.saleHandler.GetSummary)
				sales.GET("/:id", r.saleHandler.GetByID)
				sales.PUT("/:id", r.saleHandler.Update)
				sales.POST("/:id/pay", r.saleHandler.ProcessPayment)
				sales.POST("/:id/void", r.saleHandler.VoidSale)
			}
		}
	}

	return r.engine
}

// GetEngine returns the gin engine
func (r *Router) GetEngine() *gin.Engine {
	return r.engine
}
