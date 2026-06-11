package database

import (
	"fmt"
	"log"
	"time"

	"github.com/university/complaints-portal/internal/config"
	"github.com/university/complaints-portal/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect opens and pings the PostgreSQL database.
func Connect(cfg *config.Config) (*gorm.DB, error) {
	logLevel := logger.Silent
	if cfg.Env == "development" {
		logLevel = logger.Info
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	if err != nil {
		return nil, fmt.Errorf("gorm open: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}

	log.Println("✅  database connected")
	return db, nil
}

// Migrate runs auto-migration for all models.
func Migrate(db *gorm.DB) error {
	log.Println("🔄  running migrations …")
	err := db.AutoMigrate(
		&models.Department{},
		&models.User{},
		&models.Complaint{},
		&models.Comment{},
		&models.Attachment{},
		&models.AuditLog{},
		&models.Notification{},
		&models.RefreshToken{},
	)
	if err != nil {
		return fmt.Errorf("automigrate: %w", err)
	}
	log.Println("✅  migrations complete")
	return nil
}

// Seed inserts demo data if the users table is empty.
func Seed(db *gorm.DB) error {
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		log.Println("⏭️  seed skipped (data already exists)")
		return nil
	}

	log.Println("🌱  seeding database …")

	// ── Departments ──────────────────────────────────────────────────────────
	departments := []models.Department{
		{Name: "Computer Science", Code: "CS", Description: strPtr("School of Computing and IT")},
		{Name: "Business Administration", Code: "BBA", Description: strPtr("School of Business")},
		{Name: "Student Affairs", Code: "SA", Description: strPtr("Central student welfare office")},
		{Name: "Finance Office", Code: "FIN", Description: strPtr("Fees, bursaries and finance")},
		{Name: "Facilities Management", Code: "FAC", Description: strPtr("Campus infrastructure and services")},
	}
	if err := db.Create(&departments).Error; err != nil {
		return err
	}

	// ── Users ─────────────────────────────────────────────────────────────────
	hash := func(pw string) string {
		b, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
		return string(b)
	}

	csDept := "Computer Science"
	finDept := "Finance Office"
	saDept  := "Student Affairs"

	sid1 := "CS/2021/001"
	sid2 := "BBA/2022/045"
	sid3 := "CS/2023/112"
	sid4 := "BBA/2021/088"

	users := []models.User{
		// Students
		{
			Email: "alice.mwangi@student.university.ac", PasswordHash: hash("Password123!"),
			FirstName: "Alice", LastName: "Mwangi", StudentID: &sid1,
			Role: models.RoleStudent, EmailVerified: true, IsActive: true,
		},
		{
			Email: "brian.ochieng@student.university.ac", PasswordHash: hash("Password123!"),
			FirstName: "Brian", LastName: "Ochieng", StudentID: &sid2,
			Role: models.RoleStudent, EmailVerified: true, IsActive: true,
		},
		{
			Email: "cynthia.kamau@student.university.ac", PasswordHash: hash("Password123!"),
			FirstName: "Cynthia", LastName: "Kamau", StudentID: &sid3,
			Role: models.RoleStudent, EmailVerified: true, IsActive: true,
		},
		{
			Email: "david.njoroge@student.university.ac", PasswordHash: hash("Password123!"),
			FirstName: "David", LastName: "Njoroge", StudentID: &sid4,
			Role: models.RoleStudent, EmailVerified: true, IsActive: true,
		},
		// Dept Admins
		{
			Email: "admin.cs@university.ac", PasswordHash: hash("Admin123!"),
			FirstName: "Prof. James", LastName: "Kariuki",
			Role: models.RoleDeptAdmin, Department: &csDept, EmailVerified: true, IsActive: true,
		},
		{
			Email: "admin.finance@university.ac", PasswordHash: hash("Admin123!"),
			FirstName: "Mary", LastName: "Wanjiku",
			Role: models.RoleDeptAdmin, Department: &finDept, EmailVerified: true, IsActive: true,
		},
		// Super Admin
		{
			Email: "superadmin@university.ac", PasswordHash: hash("SuperAdmin123!"),
			FirstName: "Dr. Samuel", LastName: "Mutua",
			Role: models.RoleSuperAdmin, Department: &saDept, EmailVerified: true, IsActive: true,
		},
		// Sys Admin
		{
			Email: "sysadmin@university.ac", PasswordHash: hash("SysAdmin123!"),
			FirstName: "IT", LastName: "Administrator",
			Role: models.RoleSysAdmin, EmailVerified: true, IsActive: true,
		},
	}
	if err := db.Create(&users).Error; err != nil {
		return err
	}

	// Map by email for FK lookups
	userMap := map[string]*models.User{}
	for i := range users {
		userMap[users[i].Email] = &users[i]
	}

	alice    := userMap["alice.mwangi@student.university.ac"]
	brian    := userMap["brian.ochieng@student.university.ac"]
	cynthia  := userMap["cynthia.kamau@student.university.ac"]
	csAdmin  := userMap["admin.cs@university.ac"]
	finAdmin := userMap["admin.finance@university.ac"]
	super    := userMap["superadmin@university.ac"]
	finDeptID := &departments[3].ID
	csDeptID  := &departments[0].ID
	csAdminID := &csAdmin.ID
	finAdminID := &finAdmin.ID
	superID   := &super.ID

	t := func(d string) *time.Time {
		p, _ := time.Parse("2006-01-02", d)
		return &p
	}

	// ── Complaints ────────────────────────────────────────────────────────────
	star4 := 4
	star2 := 2
	noteGood := "Issue was handled promptly, thank you."
	noteBad  := "Took too long and response was not satisfactory."

	complaints := []models.Complaint{
		{
			ReferenceNumber: "UNI-2025-0001",
			Title: "Missing CAT marks for Data Structures course",
			Description: "I sat the CAT on 15 March 2025 and submitted my paper. However my marks are still not uploaded on the student portal three weeks later. I have emailed the lecturer twice with no response.",
			Category: models.CategoryAcademic, Status: models.StatusResolved,
			IsUrgent: true, StudentID: alice.ID, AssignedToID: csAdminID, DepartmentID: csDeptID,
			ResolvedAt: t("2025-04-02"), SatisfactionRating: &star4, SatisfactionNote: &noteGood,
		},
		{
			ReferenceNumber: "UNI-2025-0002",
			Title: "Incorrect fee statement — charged twice for library",
			Description: "My semester statement shows two library levies of KES 3,500 each. I believe this is a billing error and I would like a refund or correction before the fee deadline.",
			Category: models.CategoryFinancial, Status: models.StatusUnderReview,
			IsUrgent: true, StudentID: brian.ID, AssignedToID: finAdminID, DepartmentID: finDeptID,
		},
		{
			ReferenceNumber: "UNI-2025-0003",
			Title: "Lab computers in Lab 3B frequently crashing",
			Description: "The desktop computers in Lab 3B on the ground floor of the Science block crash every 30-40 minutes. This is disrupting our practical sessions. At least 8 of the 20 machines are affected.",
			Category: models.CategoryFacilities, Status: models.StatusSubmitted,
			StudentID: cynthia.ID,
		},
		{
			ReferenceNumber: "UNI-2025-0004",
			Title: "Lecturer was verbally abusive during a tutorial",
			Description: "During the Operating Systems tutorial on 28 April 2025, the lecturer used demeaning language towards me in front of the class when I asked a question. I felt humiliated and it affected my ability to participate.",
			Category: models.CategoryStaffConduct, Status: models.StatusEscalated,
			IsUrgent: true, StudentID: alice.ID, AssignedToID: superID, DepartmentID: csDeptID,
		},
		{
			ReferenceNumber: "UNI-2025-0005",
			Title: "Bursary application not processed after 6 weeks",
			Description: "I submitted my government bursary application through the finance office on 10 March 2025. It is now 6 weeks later and I have not received any update. My registration is at risk.",
			Category: models.CategoryFinancial, Status: models.StatusClosed,
			StudentID: brian.ID, AssignedToID: finAdminID, DepartmentID: finDeptID,
			ResolvedAt: t("2025-04-20"), ClosedAt: t("2025-04-25"),
			SatisfactionRating: &star2, SatisfactionNote: &noteBad,
		},
		{
			ReferenceNumber: "UNI-2025-0006",
			Title: "Thesis submission portal shows error 500",
			Description: "I am trying to upload my final thesis draft through the postgraduate portal but I get an internal server error every time I click submit. I have tried three different browsers.",
			Category: models.CategoryAcademic, Status: models.StatusPendingInfo,
			StudentID: cynthia.ID, AssignedToID: csAdminID, DepartmentID: csDeptID,
		},
	}
	if err := db.Create(&complaints).Error; err != nil {
		return err
	}

	// ── Comments ──────────────────────────────────────────────────────────────
	comments := []models.Comment{
		// complaint 0 — resolved
		{ComplaintID: complaints[0].ID, AuthorID: csAdmin.ID, Body: "Thank you for flagging this. I have contacted the lecturer and the marks will be uploaded within 48 hours.", IsAdminReply: true},
		{ComplaintID: complaints[0].ID, AuthorID: alice.ID, Body: "Thank you, I can now see the marks on the portal."},
		// complaint 1 — under review
		{ComplaintID: complaints[1].ID, AuthorID: finAdmin.ID, Body: "We are reviewing your fee statement. This may have been caused by a system migration on 1 March. We will revert within 2 business days.", IsAdminReply: true},
		{ComplaintID: complaints[1].ID, AuthorID: finAdmin.ID, Body: "Internal note: check batch job run on 2025-03-01 for double-billing bug.", IsInternal: true},
		// complaint 3 — escalated
		{ComplaintID: complaints[3].ID, AuthorID: csAdmin.ID, Body: "This has been escalated to the Dean of Students due to the seriousness of the allegation. You will be contacted within 3 business days.", IsAdminReply: true},
		{ComplaintID: complaints[3].ID, AuthorID: super.ID, Body: "Internal: Initiated formal hearing process. Lecturer notified.", IsInternal: true},
		// complaint 5 — pending info
		{ComplaintID: complaints[5].ID, AuthorID: csAdmin.ID, Body: "Could you please share a screenshot of the error and let us know your student ID and browser version? This will help our IT team reproduce the issue.", IsAdminReply: true},
	}
	if err := db.Create(&comments).Error; err != nil {
		return err
	}

	// ── Audit Logs ────────────────────────────────────────────────────────────
	submitted := "submitted"
	underReview := "under_review"
	escalated := "escalated"
	resolved := "resolved"
	closed := "closed"
	pendingInfo := "pending_info"

	auditLogs := []models.AuditLog{
		{ComplaintID: complaints[0].ID, ActorID: alice.ID, Action: "complaint_created", NewValue: &submitted},
		{ComplaintID: complaints[0].ID, ActorID: csAdmin.ID, Action: "status_changed", OldValue: &submitted, NewValue: &underReview},
		{ComplaintID: complaints[0].ID, ActorID: csAdmin.ID, Action: "status_changed", OldValue: &underReview, NewValue: &resolved},
		{ComplaintID: complaints[1].ID, ActorID: brian.ID, Action: "complaint_created", NewValue: &submitted},
		{ComplaintID: complaints[1].ID, ActorID: finAdmin.ID, Action: "status_changed", OldValue: &submitted, NewValue: &underReview},
		{ComplaintID: complaints[3].ID, ActorID: alice.ID, Action: "complaint_created", NewValue: &submitted},
		{ComplaintID: complaints[3].ID, ActorID: csAdmin.ID, Action: "status_changed", OldValue: &submitted, NewValue: &escalated},
		{ComplaintID: complaints[4].ID, ActorID: brian.ID, Action: "complaint_created", NewValue: &submitted},
		{ComplaintID: complaints[4].ID, ActorID: finAdmin.ID, Action: "status_changed", OldValue: &submitted, NewValue: &resolved},
		{ComplaintID: complaints[4].ID, ActorID: brian.ID, Action: "status_changed", OldValue: &resolved, NewValue: &closed, Note: strPtr("Student confirmed resolution")},
		{ComplaintID: complaints[5].ID, ActorID: cynthia.ID, Action: "complaint_created", NewValue: &submitted},
		{ComplaintID: complaints[5].ID, ActorID: csAdmin.ID, Action: "status_changed", OldValue: &submitted, NewValue: &pendingInfo},
	}
	if err := db.Create(&auditLogs).Error; err != nil {
		return err
	}

	// ── Notifications ─────────────────────────────────────────────────────────
	c0id := &complaints[0].ID
	c1id := &complaints[1].ID
	c3id := &complaints[3].ID

	notifications := []models.Notification{
		{UserID: alice.ID, ComplaintID: c0id, Type: models.NotifStatusChange, Title: "Complaint Resolved", Body: "Your complaint UNI-2025-0001 has been resolved. Please review and close it.", IsRead: true},
		{UserID: brian.ID, ComplaintID: c1id, Type: models.NotifStatusChange, Title: "Complaint Under Review", Body: "Your complaint UNI-2025-0002 is now under review by the Finance Office.", IsRead: false},
		{UserID: alice.ID, ComplaintID: c3id, Type: models.NotifEscalated, Title: "Complaint Escalated", Body: "Your complaint UNI-2025-0004 has been escalated to the Dean of Students.", IsRead: true},
		{UserID: csAdmin.ID, ComplaintID: c3id, Type: models.NotifNewComplaint, Title: "New Urgent Complaint Assigned", Body: "A new urgent complaint UNI-2025-0004 has been assigned to you.", IsRead: true},
		{UserID: finAdmin.ID, ComplaintID: c1id, Type: models.NotifNewComplaint, Title: "New Complaint Assigned", Body: "Complaint UNI-2025-0002 has been assigned to the Finance Office.", IsRead: false},
	}
	if err := db.Create(&notifications).Error; err != nil {
		return err
	}

	log.Println("✅  seed complete")
	log.Println("   📧  student:    alice.mwangi@student.university.ac  / Password123!")
	log.Println("   📧  dept admin: admin.cs@university.ac              / Admin123!")
	log.Println("   📧  super admin:superadmin@university.ac            / SuperAdmin123!")
	return nil
}

func strPtr(s string) *string { return &s }
