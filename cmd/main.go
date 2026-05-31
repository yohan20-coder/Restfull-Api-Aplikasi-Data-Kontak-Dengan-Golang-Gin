package main

import (
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"go-restful-api/config"
	"go-restful-api/internal/handler"
	"go-restful-api/internal/middleware"
	"go-restful-api/internal/repository"
	"go-restful-api/internal/service"
)

func main() {
	// ── 1. Koneksi Database ──────────────────────────────────────────────────
	db := config.NewDB()
	defer db.Close()

	// ── 2. Repository Layer (akses data) ────────────────────────────────────
	userRepo := repository.NewUserRepository(db)
	contactRepo := repository.NewContactRepository(db)
	addressRepo := repository.NewAddressRepository(db)

	// ── 3. Service Layer (business logic) ────────────────────────────────────
	userSvc := service.NewUserService(userRepo)
	contactSvc := service.NewContactService(contactRepo)
	addressSvc := service.NewAddressService(addressRepo, contactRepo)

	// ── 4. Handler Layer (HTTP) ──────────────────────────────────────────────
	userHandler := handler.NewUserHandler(userSvc)
	contactHandler := handler.NewContactHandler(contactSvc)
	addressHandler := handler.NewAddressHandler(addressSvc)

	// ── 5. Router ────────────────────────────────────────────────────────────
	r := gin.Default()

	// Hindari warning trusted proxies
	r.SetTrustedProxies(nil)

	// CORS Middleware
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:3000",
			"http://localhost:5173",
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
			"Accept",
		},
		ExposeHeaders: []string{
			"Content-Length",
		},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	api := r.Group("/api")
	{
		// Public routes (tidak perlu token)
		users := api.Group("/users")
		{
			users.POST("", userHandler.Register)
			users.POST("/login", userHandler.Login)
		}

		// Protected routes (wajib ada token di header Authorization)
		auth := api.Group("", middleware.AuthMiddleware(userSvc))
		{
			// User routes
			auth.GET("/users/current", userHandler.GetCurrent)
			auth.PATCH("/users/current", userHandler.Update)
			auth.DELETE("/users/logout", userHandler.Logout)

			// Contact routes
			contacts := auth.Group("/contacts")
			{
				contacts.POST("", contactHandler.Create)
				contacts.GET("", contactHandler.Search)

				contacts.GET("/:contactId", contactHandler.Get)
				contacts.PUT("/:contactId", contactHandler.Update)
				contacts.DELETE("/:contactId", contactHandler.Delete)

				// Address routes
				contacts.POST("/:contactId/addresses", addressHandler.Create)
				contacts.GET("/:contactId/addresses", addressHandler.List)
				contacts.GET("/:contactId/addresses/:addressId", addressHandler.Get)
				contacts.PUT("/:contactId/addresses/:addressId", addressHandler.Update)
				contacts.DELETE("/:contactId/addresses/:addressId", addressHandler.Delete)
			}
		}
	}

	// ── 6. Start Server ──────────────────────────────────────────────────────
	log.Println("Server berjalan di :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
