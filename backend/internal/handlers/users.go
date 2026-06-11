package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/university/complaints-portal/internal/middleware"
	"github.com/university/complaints-portal/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ─── Users ────────────────────────────────────────────────────────────────────

type UserHandler struct {
	DB *gorm.DB
}

// GET /users  (admin)
func (h *UserHandler) List(c *gin.Context) {
	role := c.Query("role")
	dept := c.Query("department")
	search := c.Query("search")

	db := h.DB.Model(&models.User{})
	if role != "" {
		db = db.Where("role = ?", role)
	}
	if dept != "" {
		db = db.Where("department = ?", dept)
	}
	if search != "" {
		like := "%" + search + "%"
		db = db.Where("email ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ?", like, like, like)
	}

	var users []models.User
	db.Omit("password_hash").Find(&users)
	c.JSON(http.StatusOK, users)
}

// GET /users/:id
func (h *UserHandler) Get(c *gin.Context) {
	callerID := middleware.GetCallerID(c)
	callerRole := middleware.GetCallerRole(c)

	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	// Students can only fetch their own profile
	if callerRole == models.RoleStudent && callerID != targetID {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	var user models.User
	if err := h.DB.First(&user, "id = ?", targetID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, toProfile(&user))
}

// PATCH /users/:id  (sys admin: update role / active; any user: update own profile)
func (h *UserHandler) Update(c *gin.Context) {
	callerID := middleware.GetCallerID(c)
	callerRole := middleware.GetCallerRole(c)

	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	if callerRole == models.RoleStudent && callerID != targetID {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	var user models.User
	if err := h.DB.First(&user, "id = ?", targetID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	type UpdateReq struct {
		FirstName   *string          `json:"first_name"`
		LastName    *string          `json:"last_name"`
		PhoneNumber *string          `json:"phone_number"`
		Department  *string          `json:"department"`
		Role        *models.UserRole `json:"role"`        // sys admin only
		IsActive    *bool            `json:"is_active"`   // sys admin only
	}
	var req UpdateReq
	c.ShouldBindJSON(&req)

	updates := map[string]interface{}{}
	if req.FirstName != nil {
		updates["first_name"] = *req.FirstName
	}
	if req.LastName != nil {
		updates["last_name"] = *req.LastName
	}
	if req.PhoneNumber != nil {
		updates["phone_number"] = *req.PhoneNumber
	}
	// Privileged fields
	if callerRole == models.RoleSysAdmin || callerRole == models.RoleSuperAdmin {
		if req.Role != nil {
			updates["role"] = *req.Role
		}
		if req.IsActive != nil {
			updates["is_active"] = *req.IsActive
		}
		if req.Department != nil {
			updates["department"] = *req.Department
		}
	}

	h.DB.Model(&user).Updates(updates)
	c.JSON(http.StatusOK, toProfile(&user))
}

// POST /users/:id/change-password
func (h *UserHandler) ChangePassword(c *gin.Context) {
	callerID := middleware.GetCallerID(c)
	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil || callerID != targetID {
		c.JSON(http.StatusForbidden, gin.H{"error": "can only change your own password"})
		return
	}

	type Req struct {
		CurrentPassword string `json:"current_password" binding:"required"`
		NewPassword     string `json:"new_password"     binding:"required,min=8"`
	}
	var req Req
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	h.DB.First(&user, "id = ?", callerID)

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "current password is incorrect"})
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	h.DB.Model(&user).Update("password_hash", string(hash))
	c.JSON(http.StatusOK, gin.H{"message": "password updated"})
}

// ─── Notifications ────────────────────────────────────────────────────────────

type NotificationHandler struct {
	DB *gorm.DB
}

// GET /notifications
func (h *NotificationHandler) List(c *gin.Context) {
	callerID := middleware.GetCallerID(c)
	unreadOnly := c.Query("unread_only") == "true"

	db := h.DB.Where("user_id = ?", callerID).Preload("Complaint")
	if unreadOnly {
		db = db.Where("is_read = false")
	}

	var notifs []models.Notification
	db.Order("created_at DESC").Limit(50).Find(&notifs)

	var unreadCount int64
	h.DB.Model(&models.Notification{}).Where("user_id = ? AND is_read = false", callerID).Count(&unreadCount)

	c.JSON(http.StatusOK, gin.H{"data": notifs, "unread_count": unreadCount})
}

// PATCH /notifications/:id/read
func (h *NotificationHandler) MarkRead(c *gin.Context) {
	notifID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	callerID := middleware.GetCallerID(c)

	var n models.Notification
	if err := h.DB.First(&n, "id = ? AND user_id = ?", notifID, callerID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "notification not found"})
		return
	}

	h.DB.Model(&n).Updates(map[string]interface{}{"is_read": true, "read_at": gorm.Expr("NOW()")})
	c.JSON(http.StatusOK, gin.H{"message": "marked as read"})
}

// POST /notifications/read-all
func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	callerID := middleware.GetCallerID(c)
	h.DB.Model(&models.Notification{}).
		Where("user_id = ? AND is_read = false", callerID).
		Updates(map[string]interface{}{"is_read": true, "read_at": gorm.Expr("NOW()")})
	c.JSON(http.StatusOK, gin.H{"message": "all notifications marked as read"})
}

// ─── Departments ──────────────────────────────────────────────────────────────

type DepartmentHandler struct {
	DB *gorm.DB
}

func (h *DepartmentHandler) List(c *gin.Context) {
	var depts []models.Department
	h.DB.Where("is_active = true").Find(&depts)
	c.JSON(http.StatusOK, depts)
}

func (h *DepartmentHandler) Create(c *gin.Context) {
	var dept models.Department
	if err := c.ShouldBindJSON(&dept); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.DB.Create(&dept).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create department"})
		return
	}
	c.JSON(http.StatusCreated, dept)
}
