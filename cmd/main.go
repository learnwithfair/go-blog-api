package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/learnwithfair/blog-api/config"
	"github.com/learnwithfair/blog-api/controllers"
	"github.com/learnwithfair/blog-api/database"
	"github.com/learnwithfair/blog-api/middleware"
	"github.com/learnwithfair/blog-api/repositories"
	"github.com/learnwithfair/blog-api/routes"
	"github.com/learnwithfair/blog-api/services"
	"github.com/learnwithfair/blog-api/utils"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Utilities
	jwtUtil := utils.NewJWTUtil(cfg.JWTSecret, cfg.JWTExpiryHours)

	// Repositories
	userRepo := repositories.NewUserRepository(db)
	blogRepo := repositories.NewBlogRepository(db)

	// Services
	authService := services.NewAuthService(userRepo, jwtUtil)
	blogService := services.NewBlogService(blogRepo)

	// Controllers
	authController := controllers.NewAuthController(authService)
	blogController := controllers.NewBlogController(blogService)

	// Router
	engine := gin.New()
	engine.Use(middleware.Logger())
	engine.Use(middleware.Recovery())
	router := routes.NewRouter(engine, authController, blogController, jwtUtil)
	router.Setup()

	addr := ":" + cfg.AppPort
	log.Printf("Server running on %s in %s mode", addr, cfg.AppEnv)

	if err := engine.Run(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
