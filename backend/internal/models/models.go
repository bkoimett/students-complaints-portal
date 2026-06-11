package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ─── Enums ────────────────────────────────────────────────────────────────────

type UserRole string

const (
	RoleStudent   UserRole = "student"
	RoleDeptAdmin UserRole = "dept_admin"
	RoleSuperAdmin UserRole = "super_admin"
	RoleSysAdmin  UserRole = "sys_admin"
)

type ComplaintStatus string

const (
	StatusSubmitted   ComplaintStatus = "submitted"
	StatusUnderReview ComplaintStatus = "under_review"
	StatusPendingInfo ComplaintStatus = "pending_info"
	StatusEscalated   ComplaintStatus = "escalated"
	StatusResolved    ComplaintStatus = "resolved"
	StatusClosed      ComplaintStatus = "closed"
)

type ComplaintCategory string

const (
	CategoryAcademic       ComplaintCategory = "academic"
	CategoryFinancial      ComplaintCategory = "financial"
	CategoryFacilities     ComplaintCategory = "facilities"
	CategoryStaffConduct   ComplaintCategory = "staff_conduct"
	CategoryHarassment     ComplaintCategory = "harassment_discrimination"
	CategoryOther          ComplaintCategory = "other"
)

type NotificationType string

const (
	NotifStatusChange NotificationType = "status_change"
	NotifNewResponse  NotificationType = "new_response"
	NotifAssigned     NotificationType = "assigned"
	NotifEscalated    NotificationType = "escalated"
	NotifNewComplaint NotificationType = "new_complaint"
	NotifFollowUp     NotificationType = "follow_up"
)

// ─── Base Model ───────────────────────────────────────────────────────────────

type Base struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (b *Base) BeforeCreate(tx *gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return nil
}

// ─── User ─────────────────────────────────────────────────────────────────────

type User struct {
	Base
	Email          string     `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash   string     `gorm:"not null" json:"-"`
	FirstName      string     `gorm:"not null" json:"first_name"`
	LastName       string     `gorm:"not null" json:"last_name"`
	StudentID      *string    `gorm:"uniqueIndex" json:"student_id,omitempty"` // only for students
	Role           UserRole   `gorm:"not null;default:'student'" json:"role"`
	Department     *string    `json:"department,omitempty"`
	PhoneNumber    *string    `json:"phone_number,omitempty"`
	IsActive       bool       `gorm:"default:true" json:"is_active"`
	LastLoginAt    *time.Time `json:"last_login_at,omitempty"`
	EmailVerified  bool       `gorm:"default:false" json:"email_verified"`
	VerifyToken    *string    `json:"-"`
	ResetToken     *string    `json:"-"`
	ResetTokenExp  *time.Time `json:"-"`

	// Relations
	Complaints         []Complaint         `gorm:"foreignKey:StudentID" json:"-"`
	AssignedComplaints []Complaint         `gorm:"foreignKey:AssignedToID" json:"-"`
	Notifications      []Notification      `gorm:"foreignKey:UserID" json:"-"`
}

func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

// ─── Complaint ────────────────────────────────────────────────────────────────

type Complaint struct {
	Base
	ReferenceNumber string            `gorm:"uniqueIndex;not null" json:"reference_number"`
	Title           string            `gorm:"not null" json:"title"`
	Description     string            `gorm:"type:text;not null" json:"description"`
	Category        ComplaintCategory `gorm:"not null" json:"category"`
	Status          ComplaintStatus   `gorm:"not null;default:'submitted'" json:"status"`
	IsUrgent        bool              `gorm:"default:false" json:"is_urgent"`
	IsAnonymous     bool              `gorm:"default:false" json:"is_anonymous"` // Phase 2

	// Foreign Keys
	StudentID    uuid.UUID  `gorm:"type:uuid;not null" json:"student_id"`
	AssignedToID *uuid.UUID `gorm:"type:uuid" json:"assigned_to_id,omitempty"`
	DepartmentID *uuid.UUID `gorm:"type:uuid" json:"department_id,omitempty"`

	// Auto-close tracking
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
	ClosedAt    *time.Time `json:"closed_at,omitempty"`

	// Rating (after close)
	SatisfactionRating *int    `json:"satisfaction_rating,omitempty"` // 1-5
	SatisfactionNote   *string `json:"satisfaction_note,omitempty"`

	// Relations
	Student    User             `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	AssignedTo *User            `gorm:"foreignKey:AssignedToID" json:"assigned_to,omitempty"`
	Department *Department      `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	Attachments []Attachment    `gorm:"foreignKey:ComplaintID" json:"attachments,omitempty"`
	Comments    []Comment       `gorm:"foreignKey:ComplaintID" json:"comments,omitempty"`
	AuditLogs   []AuditLog      `gorm:"foreignKey:ComplaintID" json:"audit_logs,omitempty"`
}

// ─── Department ───────────────────────────────────────────────────────────────

type Department struct {
	Base
	Name        string  `gorm:"uniqueIndex;not null" json:"name"`
	Code        string  `gorm:"uniqueIndex;not null" json:"code"`
	Description *string `json:"description,omitempty"`
	IsActive    bool    `gorm:"default:true" json:"is_active"`

	Users      []User       `gorm:"foreignKey:Department;references:Name" json:"-"`
	Complaints []Complaint  `gorm:"foreignKey:DepartmentID" json:"-"`
}

// ─── Comment ──────────────────────────────────────────────────────────────────

type Comment struct {
	Base
	ComplaintID  uuid.UUID `gorm:"type:uuid;not null;index" json:"complaint_id"`
	AuthorID     uuid.UUID `gorm:"type:uuid;not null" json:"author_id"`
	Body         string    `gorm:"type:text;not null" json:"body"`
	IsInternal   bool      `gorm:"default:false" json:"is_internal"` // admin-only notes
	IsAdminReply bool      `gorm:"default:false" json:"is_admin_reply"`

	// Relations
	Author    User       `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Complaint Complaint  `gorm:"foreignKey:ComplaintID" json:"-"`
}

// ─── Attachment ───────────────────────────────────────────────────────────────

type Attachment struct {
	Base
	ComplaintID  uuid.UUID `gorm:"type:uuid;not null;index" json:"complaint_id"`
	UploaderID   uuid.UUID `gorm:"type:uuid;not null" json:"uploader_id"`
	FileName     string    `gorm:"not null" json:"file_name"`
	StoragePath  string    `gorm:"not null" json:"-"`  // never expose internal path
	PublicURL    string    `json:"url"`
	ContentType  string    `json:"content_type"`
	SizeBytes    int64     `json:"size_bytes"`

	Uploader  User      `gorm:"foreignKey:UploaderID" json:"uploader,omitempty"`
}

// ─── AuditLog ─────────────────────────────────────────────────────────────────

type AuditLog struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	ComplaintID uuid.UUID `gorm:"type:uuid;not null;index" json:"complaint_id"`
	ActorID     uuid.UUID `gorm:"type:uuid;not null" json:"actor_id"`
	Action      string    `gorm:"not null" json:"action"`      // e.g. "status_changed"
	OldValue    *string   `json:"old_value,omitempty"`
	NewValue    *string   `json:"new_value,omitempty"`
	Note        *string   `json:"note,omitempty"`
	CreatedAt   time.Time `json:"created_at"`

	Actor User `gorm:"foreignKey:ActorID" json:"actor,omitempty"`
}

// ─── Notification ─────────────────────────────────────────────────────────────

type Notification struct {
	Base
	UserID      uuid.UUID        `gorm:"type:uuid;not null;index" json:"user_id"`
	ComplaintID *uuid.UUID       `gorm:"type:uuid" json:"complaint_id,omitempty"`
	Type        NotificationType `gorm:"not null" json:"type"`
	Title       string           `gorm:"not null" json:"title"`
	Body        string           `gorm:"type:text" json:"body"`
	IsRead      bool             `gorm:"default:false" json:"is_read"`
	ReadAt      *time.Time       `json:"read_at,omitempty"`

	User      User       `gorm:"foreignKey:UserID" json:"-"`
	Complaint *Complaint `gorm:"foreignKey:ComplaintID" json:"complaint,omitempty"`
}

// ─── RefreshToken ─────────────────────────────────────────────────────────────

type RefreshToken struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	Token     string    `gorm:"uniqueIndex;not null"`
	ExpiresAt time.Time `gorm:"not null"`
	CreatedAt time.Time

	User User `gorm:"foreignKey:UserID"`
}
