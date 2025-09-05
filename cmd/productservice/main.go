package main

import (
	"log"
	"os"

	"skywalking-basic/internal/productservice/config"
	"skywalking-basic/internal/productservice/database"
	"skywalking-basic/internal/productservice/handler"
	"skywalking-basic/internal/productservice/repository"
	"skywalking-basic/internal/productservice/service"

	"github.com/SkyAPM/go2sky"
	"github.com/SkyAPM/go2sky/reporter"
	ginframework "github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Load configuration
	cfg := config.Load()

	// Initialize SkyWalking
	skyWalkingOAP := os.Getenv("SKYWALKING_OAP")
	if skyWalkingOAP == "" {
		skyWalkingOAP = "skywalking-oap:11800"
	}

	r, err := reporter.NewGRPCReporter(skyWalkingOAP)
	if err != nil {
		log.Printf("Failed to create SkyWalking reporter: %v", err)
	} else {
		tracer, err := go2sky.NewTracer("productservice", go2sky.WithReporter(r))
		if err != nil {
			log.Printf("Failed to create SkyWalking tracer: %v", err)
		} else {
			log.Println("SkyWalking tracer initialized successfully")
			go2sky.SetGlobalTracer(tracer)
		}
	}

	// Initialize database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate
	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Initialize repository
	productRepo := repository.NewProductRepository(db)

	// Initialize service
	productService := service.NewProductService(productRepo)

	// Initialize handler
	productHandler := handler.NewProductHandler(productService)

	// Setup router with SkyWalking middleware
	router := ginframework.Default()

	// Add SkyWalking middleware if tracer is available
	if go2sky.GetGlobalTracer() != nil {
		router.Use(func(c *ginframework.Context) {
			span, ctx, err := go2sky.GetGlobalTracer().CreateEntrySpan(c.Request.Context(), c.Request.URL.Path, func(headerKey string) (string, error) {
				return c.Request.Header.Get(headerKey), nil
			})
			if err != nil {
				c.Next()
				return
			}
			span.SetComponent(5002) // HTTP Server component
			span.Tag(go2sky.TagHTTPMethod, c.Request.Method)
			span.Tag(go2sky.TagURL, c.Request.URL.String())
			c.Request = c.Request.WithContext(ctx)
			c.Next()
			span.Tag(go2sky.TagStatusCode, string(rune(c.Writer.Status())))
			span.End()
		})
	}
	
	// Health check
	router.GET("/health", func(c *ginframework.Context) {
		c.JSON(200, ginframework.H{"status": "ok", "service": "productservice"})
	})

	// Product routes
	v1 := router.Group("/v1")
	{
		products := v1.Group("/products")
		{
			products.POST("", productHandler.CreateProduct)
			products.GET("/:id", productHandler.GetProduct)
			products.GET("", productHandler.GetProducts)
			products.PUT("/:id", productHandler.UpdateProduct)
			products.DELETE("/:id", productHandler.DeleteProduct)
		}
	}

	// Start server
	port := os.Getenv("PRODUCT_SERVICE_PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Product service starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
