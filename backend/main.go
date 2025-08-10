package main

import (
	"log"
	"task-manager/backend/internal/handlers"
	"task-manager/backend/internal/repositories"
	"time"

	"task-manager/backend/internal/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// import "task-manager/backend/internal/services"
func main() {

	dbCfg := repositories.NewDatabaseConfig()
	db, err := dbCfg.Connect()
	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Failed to get database instance: ", err)
	}
	defer sqlDB.Close()
	authService := services.NewAuthService()
	registerService := services.NewRegisterService()
	taskService := services.NewTaskService()
	userService := services.NewUserService()

	authHandler := handlers.NewAuthHandler(db, authService)
	taskHandler := handlers.NewTaskHandler(db, taskService)
	refreshHandler := handlers.NewRefreshHandler(db, authService)
	userHandler := handlers.NewUserHandler(db, userService)
	registrationHandler := handlers.NewRegisterHandler(db, registerService)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://host.docker.internal"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	taskRoutes := r.Group("/tasks")
	taskRoutes.Use(handlers.AuthRequired())
	{
		taskRoutes.POST("", handlers.RequirePermission("task:create"), taskHandler.CreateTask)
		taskRoutes.PUT("/:id", handlers.RequirePermission("task:update"), taskHandler.UpdateTask)
		taskRoutes.DELETE("/:id", handlers.RequirePermission("task:delete"), taskHandler.DeleteTask)
		taskRoutes.GET("/:id", handlers.RequirePermission("task:read"), taskHandler.GetTaskByID)
		taskRoutes.GET("", handlers.RequirePermission("task:read"), taskHandler.GetTasks)
	}
	v1 := r.Group("/api/v1")
	{
		authRoutes := v1.Group("/auth")
		{
			authRoutes.POST("/register", registrationHandler.Registration)
			authRoutes.POST("/login", authHandler.Token)
			authRoutes.POST("/refresh", refreshHandler.Refresh)
		}

		taskRoutes := v1.Group("/tasks")
		taskRoutes.Use(handlers.AuthRequired())
		{
			taskRoutes.POST("", handlers.RequirePermission("task:create"), taskHandler.CreateTask)
			taskRoutes.PUT("/:id", handlers.RequirePermission("task:update"), taskHandler.UpdateTask)
			taskRoutes.DELETE("/:id", handlers.RequirePermission("task:delete"), taskHandler.DeleteTask)
			taskRoutes.GET("/:id", handlers.RequirePermission("task:read"), taskHandler.GetTaskByID)
			taskRoutes.GET("", handlers.RequirePermission("task:read"), taskHandler.GetTasks)
		}

		userRoutes := v1.Group("/users")
		userRoutes.Use(handlers.AuthRequired())
		{
			userRoutes.DELETE("/:user_id", handlers.RequirePermission("user:delete"), userHandler.DeleteUser)
			userRoutes.GET("", handlers.RequirePermission("user:read"), userHandler.GetUsers)
			userRoutes.GET("/:user_id/tasks", handlers.RequirePermission("task:read"), taskHandler.GetTasksByUser)
			userRoutes.GET("/profile", handlers.RequirePermission("user:read"), userHandler.GetUserProfile)
			userRoutes.GET("/profile/:user_id", handlers.RequirePermission("user:read"), userHandler.GetUserProfileByUserId)
		}
	}
	r.Run(":8080")
}
