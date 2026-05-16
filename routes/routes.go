package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/learnwithfair/blog-api/controllers"
	"github.com/learnwithfair/blog-api/middleware"
	"github.com/learnwithfair/blog-api/utils"
)

type Router struct {
	engine         *gin.Engine
	authController *controllers.AuthController
	blogController *controllers.BlogController
	jwtUtil        *utils.JWTUtil
}

func NewRouter(
	engine *gin.Engine,
	authController *controllers.AuthController,
	blogController *controllers.BlogController,
	jwtUtil *utils.JWTUtil,
) *Router {
	return &Router{
		engine:         engine,
		authController: authController,
		blogController: blogController,
		jwtUtil:        jwtUtil,
	}
}

func (r *Router) Setup() {
	r.engine.Use(middleware.CORS())

	api := r.engine.Group("/api/v1")

	// Health check
	api.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Auth routes
	auth := api.Group("/auth")
	{
		auth.POST("/register", r.authController.Register)
		auth.POST("/login", r.authController.Login)
		auth.POST("/logout", middleware.Auth(r.jwtUtil), r.authController.Logout)
	}

	// Blog routes
	blogs := api.Group("/blogs")
	{
		blogs.GET("", r.blogController.GetAll)
		blogs.GET("/slug/:slug", r.blogController.GetBySlug)
		blogs.GET("/:id", r.blogController.GetByID)

		protected := blogs.Group("")
		protected.Use(middleware.Auth(r.jwtUtil))
		{
			protected.POST("", r.blogController.Create)
			protected.PUT("/:id", r.blogController.Update)
			protected.DELETE("/:id", r.blogController.Delete)
		}
	}
}
