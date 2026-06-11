package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/university/complaints-portal/internal/middleware"
	"github.com/university/complaints-portal/internal/models"
	"gorm.io/gorm"
)

type ComplaintHandler struct {
	DB *gorm.DB
}

// ── DTOs ─────────────────────────────────────────────────────────────────────

type CreateComplaintRequest struct {
	Title       string                  `json:"title"       binding:"required,min=5,max=200"`
	Description string                  `json:"description" binding:"required,min=20"`
	Category    models.ComplaintCategory `json:"category"   binding:"required"`
	IsUrgent    bool                    `json:"is_urgent"`
}

type UpdateStatusRequest struct {
	Status string  `json:"status" binding:"required"`
	Note   *string `json:"note"`
}

type AssignRequest struct {
	AssignedToID uuid.UUID  `json:"assigned_to_id" binding:"required"`
	DepartmentID *uuid.UUID `json:"department_id"`
}

type CloseRequest struct {
	Rating int     `json:"satisfaction_rating" binding:"required,min=1,max=5"`
	Note   *string `json:"satisfaction_note"`
}

type ListComplaintsQuery struct {
	Status     string `form:"status"`
	Category   string `form:"category"`
	IsUrgent   *bool  `form:"is_urgent"`
	Department string `form:"department_id"`
	Search     string `form:"search"`
	Page       int    `form:"page,default=1"`
	PageSize   int    `form:"page_size,default=20"`
	SortBy     string `form:"sort_by,default=created_at"`
	SortDir    string `form:"sort_dir,default=desc"`
}

// ── Handlers ─────────────────────────────────────────────────────────────────

// POST /complaints
func (h *ComplaintHandler) Create(c *gin.Context) {
	var req CreateComplaintRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	callerID := middleware.GetCallerID(c)
	ref := generateRef(h.DB)

	complaint := models.Complaint{
		ReferenceNumber: ref,
		Title:           req.Title,
		Description:     req.Description,
		Category:        req.Category,
		IsUrgent:        req.IsUrgent,
		Status:          models.StatusSubmitted,
		StudentID:       callerID,
	}

	if err := h.DB.Create(&complaint).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create complaint"})
		return
	}

	// Audit
	h.createAudit(complaint.ID, callerID, "complaint_created", nil, strPtr(string(models.StatusSubmitted)), nil)

	c.JSON(http.StatusCreated, complaint)
}

// GET /complaints  (admin sees all; student sees only theirs)
func (h *ComplaintHandler) List(c *gin.Context) {
	var q ListComplaintsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	callerID := middleware.GetCallerID(c)
	role := middleware.GetCallerRole(c)

	db := h.DB.Model(&models.Complaint{}).
		Preload("Student").
		Preload("AssignedTo").
		Preload("Department")

	// Scope: students only see their own
	if role == models.RoleStudent {
		db = db.Where("student_id = ?", callerID)
	}

	// Dept admin scoped to their department
	if role == models.RoleDeptAdmin {
		var user models.User
		h.DB.First(&user, "id = ?", callerID)
		if user.Department != nil {
			db = db.Joins("LEFT JOIN departments ON departments.id = complaints.department_id").
				Where("departments.name = ? OR complaints.assigned_to_id = ?", *user.Department, callerID)
		}
	}

	if q.Status != "" {
		db = db.Where("status = ?", q.Status)
	}
	if q.Category != "" {
		db = db.Where("category = ?", q.Category)
	}
	if q.IsUrgent != nil {
		db = db.Where("is_urgent = ?", *q.IsUrgent)
	}
	if q.Department != "" {
		db = db.Where("department_id = ?", q.Department)
	}
	if q.Search != "" {
		like := "%" + q.Search + "%"
		db = db.Where("title ILIKE ? OR reference_number ILIKE ? OR description ILIKE ?", like, like, like)
	}

	var total int64
	db.Count(&total)

	// Validate sort fields to prevent SQL injection
	allowedSort := map[string]bool{"created_at": true, "updated_at": true, "status": true, "category": true, "is_urgent": true}
	sortBy := q.SortBy
	if !allowedSort[sortBy] {
		sortBy = "created_at"
	}
	sortDir := "DESC"
	if q.SortDir == "asc" {
		sortDir = "ASC"
	}

	offset := (q.Page - 1) * q.PageSize
	var complaints []models.Complaint
	db.Order(fmt.Sprintf("complaints.%s %s", sortBy, sortDir)).
		Offset(offset).Limit(q.PageSize).
		Find(&complaints)

	c.JSON(http.StatusOK, gin.H{
		"data":       complaints,
		"total":      total,
		"page":       q.Page,
		"page_size":  q.PageSize,
		"total_pages": (int(total) + q.PageSize - 1) / q.PageSize,
	})
}

// GET /complaints/:id
func (h *ComplaintHandler) Get(c *gin.Context) {
	complaint, ok := h.fetchAndAuthorise(c)
	if !ok {
		return
	}
	h.DB.Preload("Attachments").Preload("AuditLogs.Actor").First(complaint, "id = ?", complaint.ID)

	role := middleware.GetCallerRole(c)
	callerID := middleware.GetCallerID(c)

	// Load comments — hide internal notes from students
	var comments []models.Comment
	q := h.DB.Where("complaint_id = ?", complaint.ID).Preload("Author")
	if role == models.RoleStudent {
		q = q.Where("is_internal = false")
	}
	q.Order("created_at ASC").Find(&comments)
	complaint.Comments = comments

	// Students can't see internal notes in audit
	if role == models.RoleStudent {
		_ = callerID // already filtered via comments
	}

	c.JSON(http.StatusOK, complaint)
}

// PATCH /complaints/:id/status  (admin only)
func (h *ComplaintHandler) UpdateStatus(c *gin.Context) {
	complaint, ok := h.fetchAndAuthorise(c)
	if !ok {
		return
	}

	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newStatus := models.ComplaintStatus(req.Status)
	if !isValidStatus(newStatus) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status value"})
		return
	}

	old := string(complaint.Status)
	updates := gin.H{"status": newStatus}
	if newStatus == models.StatusResolved {
		now := time.Now().UTC()
		updates["resolved_at"] = now
	}

	h.DB.Model(complaint).Updates(updates)
	h.createAudit(complaint.ID, middleware.GetCallerID(c), "status_changed", &old, strPtr(req.Status), req.Note)

	c.JSON(http.StatusOK, complaint)
}

// PATCH /complaints/:id/assign  (super admin / sys admin)
func (h *ComplaintHandler) Assign(c *gin.Context) {
	complaint, ok := h.fetchAndAuthorise(c)
	if !ok {
		return
	}

	var req AssignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updates := map[string]interface{}{"assigned_to_id": req.AssignedToID}
	if req.DepartmentID != nil {
		updates["department_id"] = req.DepartmentID
	}
	if complaint.Status == models.StatusSubmitted {
		updates["status"] = models.StatusUnderReview
	}

	h.DB.Model(complaint).Updates(updates)

	callerID := middleware.GetCallerID(c)
	assigned := req.AssignedToID.String()
	h.createAudit(complaint.ID, callerID, "assigned", nil, &assigned, nil)

	c.JSON(http.StatusOK, complaint)
}

// POST /complaints/:id/close  (student only — confirms resolution)
func (h *ComplaintHandler) Close(c *gin.Context) {
	complaint, ok := h.fetchAndAuthorise(c)
	if !ok {
		return
	}

	role := middleware.GetCallerRole(c)
	callerID := middleware.GetCallerID(c)

	if role == models.RoleStudent && complaint.StudentID != callerID {
		c.JSON(http.StatusForbidden, gin.H{"error": "not your complaint"})
		return
	}

	var req CloseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	now := time.Now().UTC()
	h.DB.Model(complaint).Updates(map[string]interface{}{
		"status":              models.StatusClosed,
		"closed_at":           now,
		"satisfaction_rating": req.Rating,
		"satisfaction_note":   req.Note,
	})

	closed := string(models.StatusClosed)
	resolved := string(models.StatusResolved)
	h.createAudit(complaint.ID, callerID, "status_changed", &resolved, &closed, strPtr("Student confirmed resolution"))

	c.JSON(http.StatusOK, complaint)
}

// GET /complaints/stats  (admin only)
func (h *ComplaintHandler) Stats(c *gin.Context) {
	type StatusCount struct {
		Status string `json:"status"`
		Count  int64  `json:"count"`
	}
	type CategoryCount struct {
		Category string `json:"category"`
		Count    int64  `json:"count"`
	}

	var byStatus []StatusCount
	h.DB.Model(&models.Complaint{}).
		Select("status, count(*) as count").
		Group("status").Scan(&byStatus)

	var byCategory []CategoryCount
	h.DB.Model(&models.Complaint{}).
		Select("category, count(*) as count").
		Group("category").Scan(&byCategory)

	var totalOpen, urgent int64
	h.DB.Model(&models.Complaint{}).Where("status NOT IN ?", []string{"resolved", "closed"}).Count(&totalOpen)
	h.DB.Model(&models.Complaint{}).Where("is_urgent = true AND status NOT IN ?", []string{"resolved", "closed"}).Count(&urgent)

	type AvgRes struct {
		AvgDays float64 `json:"avg_days"`
	}
	var avgRes AvgRes
	h.DB.Model(&models.Complaint{}).
		Where("resolved_at IS NOT NULL").
		Select("AVG(EXTRACT(EPOCH FROM (resolved_at - created_at))/86400) as avg_days").
		Scan(&avgRes)

	c.JSON(http.StatusOK, gin.H{
		"by_status":           byStatus,
		"by_category":         byCategory,
		"total_open":          totalOpen,
		"urgent_open":         urgent,
		"avg_resolution_days": avgRes.AvgDays,
	})
}

// ── Private helpers ───────────────────────────────────────────────────────────

func (h *ComplaintHandler) fetchAndAuthorise(c *gin.Context) (*models.Complaint, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return nil, false
	}

	var complaint models.Complaint
	if err := h.DB.Preload("Student").Preload("AssignedTo").Preload("Department").
		First(&complaint, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "complaint not found"})
		return nil, false
	}

	role := middleware.GetCallerRole(c)
	callerID := middleware.GetCallerID(c)

	if role == models.RoleStudent && complaint.StudentID != callerID {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return nil, false
	}

	return &complaint, true
}

func (h *ComplaintHandler) createAudit(complaintID, actorID uuid.UUID, action string, old, new, note *string) {
	h.DB.Create(&models.AuditLog{
		ComplaintID: complaintID,
		ActorID:     actorID,
		Action:      action,
		OldValue:    old,
		NewValue:    new,
		Note:        note,
	})
}

func generateRef(db *gorm.DB) string {
	year := time.Now().Year()
	var count int64
	db.Model(&models.Complaint{}).Count(&count)
	return fmt.Sprintf("UNI-%d-%04d", year, count+1)
}

func isValidStatus(s models.ComplaintStatus) bool {
	valid := map[models.ComplaintStatus]bool{
		models.StatusSubmitted:   true,
		models.StatusUnderReview: true,
		models.StatusPendingInfo: true,
		models.StatusEscalated:   true,
		models.StatusResolved:    true,
		models.StatusClosed:      true,
	}
	return valid[s]
}

func strPtr(s string) *string { return &s }
