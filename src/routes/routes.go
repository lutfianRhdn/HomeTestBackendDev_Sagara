package routes

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"

	"HomeTestBackendDev_Sagara/src/controllers"
	"HomeTestBackendDev_Sagara/src/middleware"
	"HomeTestBackendDev_Sagara/src/repositories"
	"HomeTestBackendDev_Sagara/src/services"
)

// SetupRouter sets up the Gin router with all routes
func SetupRouter(db *gorm.DB) *gin.Engine {
	router := gin.Default()

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	roleRepo := repositories.NewRoleRepository(db)
	fieldRepo := repositories.NewFieldRepository(db)
	bookingRepo := repositories.NewBookingRepository(db)
	paymentRepo := repositories.NewPaymentRepository(db)

	// Initialize services
	userService := services.NewUserService(userRepo, roleRepo)
	roleService := services.NewRoleService(roleRepo)
	fieldService := services.NewFieldService(fieldRepo)
	bookingService := services.NewBookingService(bookingRepo, fieldRepo)
	paymentService := services.NewPaymentService(paymentRepo, bookingRepo)

	// Initialize controllers
	userController := controllers.NewUserController(userService)
	roleController := controllers.NewRoleController(roleService)
	fieldController := controllers.NewFieldController(fieldService)
	bookingController := controllers.NewBookingController(bookingService)
	paymentController := controllers.NewPaymentController(paymentService)

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Server is running",
		})
	})

	// Auth routes (public)
	auth := router.Group("/auth")
	{
		auth.POST("/register", userController.Register)
		auth.POST("/login", userController.Login)
	}

	// Role routes (protected)
	roles := router.Group("/roles")
	roles.Use(middleware.AuthMiddleware())
	{
		roles.GET("", roleController.GetAllRoles)
		roles.GET("/:id", roleController.GetRoleByID)
	}

	// User routes (protected)
	users := router.Group("/users")
	users.Use(middleware.AuthMiddleware())
	{
		users.GET("/profile", userController.GetProfile)
		users.GET("", userController.GetAllUsers)
		users.GET("/:id", userController.GetUserByID)
		users.DELETE("/:id", userController.DeleteUser)
	}

	// Field routes
	fields := router.Group("/fields")
	{
		// Public routes (user & admin can access)
		fields.GET("", middleware.AuthMiddleware(), fieldController.GetAllFields)
		fields.GET("/:id", middleware.AuthMiddleware(), fieldController.GetFieldByID)

		// Admin only routes
		fields.POST("", middleware.AuthMiddleware(), middleware.AdminMiddleware(roleRepo, userRepo), fieldController.CreateField)
		fields.PUT("/:id", middleware.AuthMiddleware(), middleware.AdminMiddleware(roleRepo, userRepo), fieldController.UpdateField)
		fields.DELETE("/:id", middleware.AuthMiddleware(), middleware.AdminMiddleware(roleRepo, userRepo), fieldController.DeleteField)
	}

	// Booking routes (protected)
	bookings := router.Group("/bookings")
	bookings.Use(middleware.AuthMiddleware())
	{
		bookings.POST("", bookingController.CreateBooking)
		bookings.GET("", bookingController.GetUserBookings)
		bookings.GET("/:id", bookingController.GetBookingByID)

		// Admin only
		bookings.GET("/all", middleware.AdminMiddleware(roleRepo, userRepo), bookingController.GetAllBookings)
	}

	// Payment routes (protected)
	payments := router.Group("/payments")
	payments.Use(middleware.AuthMiddleware())
	{
		payments.POST("", paymentController.ProcessPayment)
		payments.GET("/:id", paymentController.GetPaymentByID)

		// Admin only
		payments.GET("/all", middleware.AdminMiddleware(roleRepo, userRepo), paymentController.GetAllPayments)
	}

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
}
