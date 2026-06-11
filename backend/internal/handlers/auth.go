package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/university/complaints-portal/internal/config"
	"github.com/university/complaints-portal/internal/middleware"
	"github.com/university/complaints-portal/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

// ── DTOs ─────────────────────────────────────────────────────────────────────

type RegisterRequest struct {
	Email      string  `json:"email"       binding:"required,email"`
	Password   string  `json:"password"    binding:"required,min=8"`
	FirstName  string  `json:"first_name"  binding:"required"`
	LastName   string  `json:"last_name"   binding:"required"`
	StudentID  *string `json:"student_id"`
}

type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresIn    int         `json:"expires_in_seconds"`
	User         UserProfile `json:"user"`
}

type UserProfile struct {
	ID         uuid.UUID       `json:"id"`
	Email      string          `json:"email"`
	FirstName  string          `json:"first_name"`
	LastName   string          `json:"last_name"`
	StudentID  *string         `json:"student_id,omitempty"`
	Role       models.UserRole `json:"role"`
	Department *string         `json:"department,omitempty"`
}

// POST /auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check duplicate
	var existing models.User
	if err := h.DB.Where("email = ?", req.Email).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	user := models.User{
		Email:        req.Email,
		PasswordHash: string(hash),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		StudentID:    req.StudentID,
		Role:         models.RoleStudent,
		EmailVerified: true, // skip email verify for MVP
		IsActive:     true,
	}

	if err := h.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	resp, err := h.buildAuthResponse(&user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token error"})
		return
	}
	c.JSON(http.StatusCreated, resp)
}

// POST /auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := h.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if !user.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "account disabled"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	now := time.Now().UTC()
	h.DB.Model(&user).Update("last_login_at", now)

	resp, err := h.buildAuthResponse(&user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token error"})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// POST /auth/refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	type Req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	var req Req
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var stored models.RefreshToken
	if err := h.DB.Where("token = ? AND expires_at > ?", req.RefreshToken, time.Now()).
		Preload("User").First(&stored).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
		return
	}

	// Rotate: delete old, issue new
	h.DB.Delete(&stored)
	resp, err := h.buildAuthResponse(&stored.User)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token error"})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// POST /auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	type Req struct {
		RefreshToken string `json:"refresh_token"`
	}
	var req Req
	c.ShouldBindJSON(&req)
	if req.RefreshToken != "" {
		h.DB.Where("token = ?", req.RefreshToken).Delete(&models.RefreshToken{})
	}
	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

// GET /auth/me
func (h *AuthHandler) Me(c *gin.Context) {
	callerID := middleware.GetCallerID(c)
	var user models.User
	if err := h.DB.First(&user, "id = ?", callerID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, toProfile(&user))
}

// ── Helpers ──────────────────────────────────────────────────────────────────

func (h *AuthHandler) buildAuthResponse(user *models.User) (*AuthResponse, error) {
	accessToken, err := middleware.GenerateAccessToken(user, h.Cfg.JWTSecret, h.Cfg.JWTExpiryHours)
	if err != nil {
		return nil, err
	}

	refreshToken := uuid.NewString()
	expiry := time.Now().Add(time.Duration(h.Cfg.JWTRefreshDays) * 24 * time.Hour)
	h.DB.Create(&models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: expiry,
	})

	return &AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    h.Cfg.JWTExpiryHours * 3600,
		User:         toProfile(user),
	}, nil
}

func toProfile(u *models.User) UserProfile {
	return UserProfile{
		ID:         u.ID,
		Email:      u.Email,
		FirstName:  u.FirstName,
		LastName:   u.LastName,
		StudentID:  u.StudentID,
		Role:       u.Role,
		Department: u.Department,
	}
}
