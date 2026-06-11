package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/university/complaints-portal/internal/middleware"
	"github.com/university/complaints-portal/internal/models"
	"gorm.io/gorm"
)

type CommentHandler struct {
	DB *gorm.DB
}

type CreateCommentRequest struct {
	Body       string `json:"body"        binding:"required,min=2"`
	IsInternal bool   `json:"is_internal"`
}

// POST /complaints/:id/comments
func (h *CommentHandler) Create(c *gin.Context) {
	complaintID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid complaint id"})
		return
	}

	var complaint models.Complaint
	if err := h.DB.First(&complaint, "id = ?", complaintID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "complaint not found"})
		return
	}

	callerID := middleware.GetCallerID(c)
	role := middleware.GetCallerRole(c)

	// Students can only comment on their own complaints
	if role == models.RoleStudent && complaint.StudentID != callerID {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	// Students cannot post internal notes
	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	isInternal := req.IsInternal
	isAdminReply := false
	if role == models.RoleStudent {
		isInternal = false
	} else {
		isAdminReply = !req.IsInternal
	}

	comment := models.Comment{
		ComplaintID:  complaintID,
		AuthorID:     callerID,
		Body:         req.Body,
		IsInternal:   isInternal,
		IsAdminReply: isAdminReply,
	}

	if err := h.DB.Create(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save comment"})
		return
	}

	h.DB.Preload("Author").First(&comment, "id = ?", comment.ID)

	// Update complaint updated_at
	h.DB.Model(&complaint).Update("updated_at", comment.CreatedAt)

	c.JSON(http.StatusCreated, comment)
}

// GET /complaints/:id/comments
func (h *CommentHandler) List(c *gin.Context) {
	complaintID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid complaint id"})
		return
	}

	callerID := middleware.GetCallerID(c)
	role := middleware.GetCallerRole(c)

	var complaint models.Complaint
	if err := h.DB.First(&complaint, "id = ?", complaintID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "complaint not found"})
		return
	}

	if role == models.RoleStudent && complaint.StudentID != callerID {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	q := h.DB.Where("complaint_id = ?", complaintID).Preload("Author")
	if role == models.RoleStudent {
		q = q.Where("is_internal = false")
	}

	var comments []models.Comment
	q.Order("created_at ASC").Find(&comments)
	c.JSON(http.StatusOK, comments)
}

// DELETE /complaints/:id/comments/:comment_id  (super admin / sys admin only)
func (h *CommentHandler) Delete(c *gin.Context) {
	commentID, err := uuid.Parse(c.Param("comment_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid comment id"})
		return
	}

	var comment models.Comment
	if err := h.DB.First(&comment, "id = ?", commentID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "comment not found"})
		return
	}

	h.DB.Delete(&comment)
	c.JSON(http.StatusOK, gin.H{"message": "comment deleted"})
}
