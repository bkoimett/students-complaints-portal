package router

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/university/complaints-portal/internal/config"
	"github.com/university/complaints-portal/internal/handlers"
	"github.com/university/complaints-portal/internal/middleware"
	"github.com/university/complaints-portal/internal/models"
	"gorm.io/gorm"
)

func Setup(db *gorm.DB, cfg *config.Config) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())

	// CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.FrontendURL, cfg.AppURL},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// ── Static file serving for local uploads ────────────────────────────────
	r.Static("/uploads", cfg.StoragePath)

	// ── Health check ─────────────────────────────────────────────────────────
	r.GET("/health", func(c *gin.Context) {
		sqlDB, _ := db.DB()
		if err := sqlDB.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().UTC()})
	})

	// ── Handlers ─────────────────────────────────────────────────────────────
	authH  := &handlers.AuthHandler{DB: db, Cfg: cfg}
	compH  := &handlers.ComplaintHandler{DB: db}
	commH  := &handlers.CommentHandler{DB: db}
	userH  := &handlers.UserHandler{DB: db}
	notifH := &handlers.NotificationHandler{DB: db}
	deptH  := &handlers.DepartmentHandler{DB: db}

	v1 := r.Group("/api/v1")

	// ── Auth (public) ─────────────────────────────────────────────────────────
	auth := v1.Group("/auth")
	auth.Use(middleware.RateLimit(20, time.Minute)) // 20 req/min on auth routes
	{
		auth.POST("/register", authH.Register)
		auth.POST("/login", authH.Login)
		auth.POST("/refresh", authH.RefreshToken)
		auth.POST("/logout", authH.Logout)
		auth.GET("/me", middleware.AuthRequired(cfg.JWTSecret), authH.Me)
	}

	// ── Departments (public read) ─────────────────────────────────────────────
	v1.GET("/departments", deptH.List)

	// ── Protected routes ──────────────────────────────────────────────────────
	protected := v1.Group("/")
	protected.Use(middleware.AuthRequired(cfg.JWTSecret))

	// Complaints
	complaints := protected.Group("/complaints")
	{
		complaints.POST("",   compH.Create)  // student
		complaints.GET("",    compH.List)    // all roles (scoped)
		complaints.GET("/stats", middleware.RequireRoles(
			models.RoleDeptAdmin, models.RoleSuperAdmin, models.RoleSysAdmin,
		), compH.Stats)
		complaints.GET("/:id", compH.Get)

		// Admin actions
		complaints.PATCH("/:id/status", middleware.RequireRoles(
			models.RoleDeptAdmin, models.RoleSuperAdmin, models.RoleSysAdmin,
		), compH.UpdateStatus)

		complaints.PATCH("/:id/assign", middleware.RequireRoles(
			models.RoleSuperAdmin, models.RoleSysAdmin,
		), compH.Assign)

		// Student closes complaint
		complaints.POST("/:id/close", compH.Close)

		// Comments
		complaints.GET("/:id/comments",  commH.List)
		complaints.POST("/:id/comments", commH.Create)
		complaints.DELETE("/:id/comments/:comment_id", middleware.RequireRoles(
			models.RoleSuperAdmin, models.RoleSysAdmin,
		), commH.Delete)
	}

	// Users
	users := protected.Group("/users")
	{
		users.GET("", middleware.RequireRoles(
			models.RoleDeptAdmin, models.RoleSuperAdmin, models.RoleSysAdmin,
		), userH.List)
		users.GET("/:id",              userH.Get)
		users.PATCH("/:id",            userH.Update)
		users.POST("/:id/change-password", userH.ChangePassword)
	}

	// Departments management (admin write)
	depts := protected.Group("/departments")
	{
		depts.POST("", middleware.RequireRoles(
			models.RoleSuperAdmin, models.RoleSysAdmin,
		), deptH.Create)
	}

	// Notifications
	notifs := protected.Group("/notifications")
	{
		notifs.GET("",                notifH.List)
		notifs.PATCH("/:id/read",     notifH.MarkRead)
		notifs.POST("/read-all",      notifH.MarkAllRead)
	}

	return r
}
