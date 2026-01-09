package main

import (
	"net/http"
	"os"
	"path/filepath"
	"rubicon/config"
	"rubicon/db"
	"rubicon/handlers/adminhdl"
	"rubicon/handlers/customerhdl"
	"rubicon/services/adminsvc"
	"rubicon/services/customersvc"
	"rubicon/util/logging"
	"rubicon/util/token"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	config.LoadEnv()

	logging.InitLogging()
	defer logging.CloseLogging()

	dbConfig, err := db.LoadDBConfig()
	if err != nil {
		logging.Log.Channel("app").Error("Error loading DB config")
		return
	}

	database, err := db.InitDB(dbConfig)
	if err != nil {
		logging.Log.Channel("app").Error("Failed to initialize DB")
		return
	}
	defer database.Close()

	e := echo.New()
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"http://localhost:5180", "http://localhost:5190"},
		AllowMethods:     []string{echo.GET, echo.POST, echo.PUT, echo.DELETE, echo.OPTIONS},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization, echo.HeaderCookie},
		AllowCredentials: true,
	}))
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Start services
	adminServices := startAdminServices(database)
	customerServices := startCustomerServices(database)

	// Start handlers
	adminHandlers := startAdminHandlers(adminServices)
	customerHandlers := startCustomerHandlers(customerServices)

	// Routes
	adminRoutes(e, adminHandlers)
	customerRoutes(e, customerHandlers)

	// Static file serving
	rootDir, err := os.Getwd()
	if err != nil {
		logging.Log.Channel("app").Error("Error getting current working directory")
	} else {
		productImagesPath := filepath.Join(rootDir, "storage")
		fs := http.FileServer(http.Dir(productImagesPath))
		e.GET("/assets/products/*", echo.WrapHandler(http.StripPrefix("/assets/products/", fs)))
	}

	if err := e.Start(":8080"); err != nil {
		logging.Log.Channel("app").Error("Server failed to start: ")
	}
}

type AdminServices struct {
	Authentication  *adminsvc.Authentication
	BrandService    *adminsvc.BrandService
	CategoryService *adminsvc.CategoryService
	CustomerService *adminsvc.CustomerService
	ProductService  *adminsvc.ProductService
}

type CustomerServices struct {
	Authentication *customersvc.Authentication
	OrderService   *customersvc.OrderService
	ProductService *customersvc.ProductService
}

func startAdminServices(db *sqlx.DB) *AdminServices {
	return &AdminServices{
		Authentication:  adminsvc.NewAuthentication(db),
		BrandService:    adminsvc.NewBrandService(db),
		CategoryService: adminsvc.NewCategoryService(db),
		CustomerService: adminsvc.NewCustomerService(db),
		ProductService:  adminsvc.NewProductService(db),
	}
}

func startCustomerServices(db *sqlx.DB) *CustomerServices {
	return &CustomerServices{
		Authentication: customersvc.NewAuthentication(db),
		OrderService:   customersvc.NewOrderService(db),
		ProductService: customersvc.NewProductService(db),
	}
}

type AdminHandlers struct {
	Auth            *adminhdl.AuthHandler
	BrandHandler    *adminhdl.BrandHandler
	CategoryHandler *adminhdl.CategoryHandler
	CustomerHandler *adminhdl.CustomerHandler
	ProductHandler  *adminhdl.ProductHandler
}

type CustomerHandlers struct {
	Auth           *customerhdl.AuthHandler
	ProductHandler *customerhdl.ProductHandler
	OrderHandler   *customerhdl.OrderHandler
}

func startAdminHandlers(services *AdminServices) *AdminHandlers {
	return &AdminHandlers{
		Auth:            adminhdl.NewAuthHandler(services.Authentication),
		BrandHandler:    adminhdl.NewBrandHandler(services.BrandService),
		CategoryHandler: adminhdl.NewCategoryHandler(services.CategoryService),
		CustomerHandler: adminhdl.NewCustomerHandler(services.CustomerService),
		ProductHandler:  adminhdl.NewProductHandler(services.ProductService),
	}
}

func startCustomerHandlers(services *CustomerServices) *CustomerHandlers {
	return &CustomerHandlers{
		Auth:           customerhdl.NewAuthHandler(services.Authentication),
		ProductHandler: customerhdl.NewProductHandler(services.ProductService),
		OrderHandler:   customerhdl.NewOrderHandler(services.OrderService),
	}
}

func adminRoutes(e *echo.Echo, handlers *AdminHandlers) {
	admin := e.Group("/api/admin")

	// Auth routes
	admin.POST("/register", handlers.Auth.Register)
	admin.POST("/login", handlers.Auth.Login)

	protected := admin.Group("")
	protected.Use(adminAuthMiddleware())

	protected.GET("/brands", handlers.BrandHandler.GetAllBrands)
	protected.POST("/brands", handlers.BrandHandler.CreateBrand)
	protected.PUT("/brands/:id", handlers.BrandHandler.UpdateBrand)
	protected.DELETE("/brands/:id", handlers.BrandHandler.DeleteBrand)

	protected.GET("/categories", handlers.CategoryHandler.GetAllCategories)
	protected.POST("/categories", handlers.CategoryHandler.CreateCategory)
	protected.PUT("/categories/:id", handlers.CategoryHandler.UpdateCategory)
	protected.DELETE("/categories/:id", handlers.CategoryHandler.DeleteCategory)

	protected.GET("/products/page/:page_id", handlers.ProductHandler.GetProductCards)
	protected.GET("/products/:id", handlers.ProductHandler.GetProductWithDetails)
	protected.POST("/products", handlers.ProductHandler.CreateProduct)
	protected.PUT("/products/:id", handlers.ProductHandler.UpdateProductDetails)
	protected.GET("/products/:id/price-recommendations", handlers.ProductHandler.GetPriceRecommendations)
	protected.PUT("/products/:id/pricing", handlers.ProductHandler.UpdateProductPricing)
	protected.PUT("/products/:id/image", handlers.ProductHandler.UpdateProductImage)
	protected.POST("/products/:id/restock", handlers.ProductHandler.Restock)
	protected.PATCH("/products/:id/available", handlers.ProductHandler.MarkProductAvailable)
	protected.GET("/products/:id/reviews", handlers.ProductHandler.GetProductReviews)
	protected.GET("/products/:id/sales", handlers.ProductHandler.GetProductSales)

	protected.POST("/products/metrics", handlers.ProductHandler.UpdateMetrics)
	protected.POST("/products/discounts/generate/customer-interest", handlers.ProductHandler.GenerateCustomerInterestDiscounts)
	protected.POST("/products/discounts/generate/purchase-frequency", handlers.ProductHandler.GeneratePurchaseFrequencyDiscounts)
	protected.POST("/products/discounts/generate/bundles", handlers.ProductHandler.GenerateBundleDiscounts)
	protected.POST("/products/discounts/generate/fast-velocity", handlers.ProductHandler.GenerateFastVelocityDiscounts)
	protected.POST("/products/discounts/generate/clearance", handlers.ProductHandler.GenerateClearanceDiscounts)

	protected.POST("/products/discounts/mock/generate/customer-interest", handlers.ProductHandler.MockGenerateCustomerInterestDiscounts)
	protected.POST("/products/discounts/mock/generate/purchase-frequency", handlers.ProductHandler.MockGeneratePurchaseFrequencyDiscounts)
	protected.POST("/products/discounts/mock/generate/bundles", handlers.ProductHandler.MockGenerateBundleDiscounts)
	protected.POST("/products/discounts/mock/generate/fast-velocity", handlers.ProductHandler.MockGenerateFastVelocityDiscounts)
	protected.POST("/products/discounts/mock/generate/clearance", handlers.ProductHandler.MockGenerateClearanceDiscounts)

	protected.GET("/products/{id}/interest-rankings", handlers.ProductHandler.GetProductInterestRankings)
	protected.GET("/products/{id}/purchase-frequencies", handlers.ProductHandler.GetProductPurchaseFrequencies)
	protected.GET("/products/{id}/basket-affinities", handlers.ProductHandler.GetProductPurchaseFrequencies)
	protected.GET("/products/{id}/discounts", handlers.ProductHandler.GetProductDiscounts)

	protected.GET("/customers/page/:page_id", handlers.CustomerHandler.GetAllCustomers)
	protected.GET("/customers/:id", handlers.CustomerHandler.GetCustomerByID)
	protected.POST("/customers/update/purchase-frequency", handlers.CustomerHandler.UpdatePurchaseFrequencies)
	protected.POST("/customers/compute/frequency-ranks", handlers.CustomerHandler.ComputeFrequencyScoresAndRanks)
	protected.POST("/customers/compute/customer-ranks", handlers.CustomerHandler.ComputeCustomerRankings)
}

func customerRoutes(e *echo.Echo, handlers *CustomerHandlers) {
	customer := e.Group("/api/customer")

	// Public auth routes
	customer.POST("/register", handlers.Auth.Register)
	customer.POST("/login", handlers.Auth.Login)

	// Protected routes
	protected := customer.Group("")
	protected.Use(customerAuthMiddleware())

	// Profile/auth related
	protected.POST("/profile/create", handlers.Auth.CreateProfile)
	protected.GET("/profile", handlers.Auth.GetProfile)
	protected.PUT("/profile", handlers.Auth.EditProfile)
	protected.POST("/verify-email", handlers.Auth.VerifyEmail)
	protected.POST("/reset-password/:id", handlers.Auth.ResetPassword)

	// Products
	protected.GET("/products/page/:page_id", handlers.ProductHandler.GetProductCards)
	protected.GET("/bundles", handlers.ProductHandler.GetBundles)
	protected.GET("/products/:id", handlers.ProductHandler.GetProductWithDetails)
	protected.POST("/products/:id/wishlist", handlers.ProductHandler.AddToWishlist)
	protected.DELETE("/products/:id/wishlist", handlers.ProductHandler.RemoveFromWishlist)
	protected.GET("/wishlist", handlers.ProductHandler.GetWishlist)
	protected.POST("/products/:id/reviews", handlers.ProductHandler.ReviewProduct)
	protected.POST("/products/record/query", handlers.ProductHandler.RecordSearchQuery)
	protected.POST("/products/record/click", handlers.ProductHandler.RecordSearchClick)
	protected.POST("/products/:id/track", handlers.ProductHandler.TrackProductPageInteraction)
	protected.GET("/searches", handlers.ProductHandler.GetSearchHistory)

	// Orders / Cart
	protected.GET("/cart", handlers.OrderHandler.GetCart)
	protected.POST("/cart/items/:product_id", handlers.OrderHandler.AddItemToCart)
	protected.POST("/cart/bundles/:bundle_id", handlers.OrderHandler.AddBundleToCart)
	protected.DELETE("/cart/items/:cart_item_id", handlers.OrderHandler.RemoveItemFromCart)
	protected.DELETE("/cart/bundles/:bundle_id", handlers.OrderHandler.RemoveBundleFromCart)
	protected.DELETE("/cart", handlers.OrderHandler.ClearCart)
	protected.POST("/orders", handlers.OrderHandler.GenerateOrder)
	protected.GET("/orders", handlers.OrderHandler.GetOrder)
	protected.POST("/orders/pay", handlers.OrderHandler.Pay)
	protected.GET("/receipts", handlers.OrderHandler.GetReceipts)

	// Search analytics
	protected.POST("/search/:search_id/click/:product_id", handlers.ProductHandler.RecordSearchClick)
}

func adminAuthMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
			}
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid authorization format"})
			}
			tokenString := parts[1]
			claims, err := token.VerifyAdminToken(tokenString)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid token"})
			}
			c.Set("username", claims.Username)
			c.Set("userID", claims.ID)
			return next(c)
		}
	}
}

func customerAuthMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
			}
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid authorization format"})
			}
			tokenString := parts[1]
			claims, err := token.VerifyCustomerToken(tokenString)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid token"})
			}
			c.Set("username", claims.Username)
			c.Set("userID", claims.ID)
			return next(c)
		}
	}
}
