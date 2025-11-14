package main

import (
	"linkmefu/internal/config"
	"linkmefu/internal/handler"
	"linkmefu/internal/middleware"
	"linkmefu/internal/repository/postgres"
	"linkmefu/internal/service"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Загружаем конфигурацию
	cfg := config.Load()

	// Подключаемся к БД
	db, err := postgres.NewDB(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Инициализируем репозитории
	userRepo := postgres.NewUserRepository(db)
	postRepo := postgres.NewPostRepository(db)
	reactionRepo := postgres.NewReactionRepository(db)

	// Инициализируем сервисы
	emailService := service.NewEmailService()
	authService := service.NewAuthService(userRepo, cfg.JWTSecret, emailService)
	postService := service.NewPostService(postRepo, reactionRepo, userRepo)
	profileService := service.NewProfileService(userRepo, postRepo)
	feedService := service.NewFeedService(postRepo)

	// Инициализируем WebSocket hub
	wsHub := service.NewWebSocketHub()
	go wsHub.Run()

	// Инициализируем обработчики
	authHandler := handler.NewAuthHandler(authService)
	postHandler := handler.NewPostHandler(postService)
	profileHandler := handler.NewProfileHandler(profileService)
	feedHandler := handler.NewFeedHandler(feedService, postService)
	wsHandler := handler.NewWebSocketHandler(wsHub)

	// Настраиваем роутер
	router := gin.Default()

	// Загружаем шаблоны
	router.LoadHTMLGlob("web/template/*")

	// Статические файлы
	router.Static("/static", "./web/static")

	// Публичные маршруты
	// Публичные маршруты
	router.GET("/", func(c *gin.Context) {
		c.HTML(200, "login.html", gin.H{
			"Title": "LinkMeFu - Login",
		})
	})

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":   "healthy",
			"database": "connected",
		})
	})

	router.POST("/auth/magic-link", authHandler.RequestMagicLink)
	router.GET("/auth/callback", authHandler.MagicLinkCallback)
	router.GET("/auth/logout", authHandler.Logout)

	// Защищенные маршруты
	authorized := router.Group("/")
	authorized.Use(middleware.AuthMiddleware(authService))
	authorized.Use(middleware.RateLimit(100)) // 100 запросов в минуту

	{
		// Feed
		authorized.GET("/feed", feedHandler.GetFeedPage)
		authorized.GET("/api/feed", feedHandler.GetGlobalFeed)
		authorized.GET("/api/feed/teachers", feedHandler.GetTeachersFeed)

		// Posts
		authorized.POST("/api/posts", postHandler.CreatePost)
		authorized.POST("/api/posts/:id/reply", postHandler.CreateReply)
		authorized.POST("/api/posts/:id/like", postHandler.ToggleLike)
		authorized.GET("/api/posts/:id", postHandler.GetPost)

		// Profile
		authorized.GET("/profile", profileHandler.GetProfilePage)
		authorized.GET("/api/profile", profileHandler.GetProfile)
		authorized.PUT("/api/profile", profileHandler.UpdateProfile)
		authorized.GET("/api/profile/posts", profileHandler.GetUserPosts)
		authorized.POST("/api/profile/sync-github", profileHandler.SyncWithGitHub)

		// WebSocket
		authorized.GET("/ws", wsHandler.HandleWebSocket)
		authorized.POST("/api/broadcast", wsHandler.BroadcastPost)
	}

	// Запускаем сервер
	log.Printf("Server starting on port %s", cfg.Port)
	log.Fatal(router.Run(":" + cfg.Port))
}
