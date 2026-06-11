package email

import (
	"fmt"
	"log"

	"github.com/university/complaints-portal/internal/config"
	"gopkg.in/gomail.v2"
)

type Service struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Service {
	return &Service{cfg: cfg}
}

func (s *Service) Send(to, subject, htmlBody string) error {
	if s.cfg.SMTPUser == "" {
		log.Printf("[email-dev] TO:%s  SUBJECT:%s\n%s", to, subject, htmlBody)
		return nil
	}

	m := gomail.NewMessage()
	m.SetHeader("From", s.cfg.SMTPFrom)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", htmlBody)

	d := gomail.NewDialer(s.cfg.SMTPHost, s.cfg.SMTPPort, s.cfg.SMTPUser, s.cfg.SMTPPassword)
	return d.DialAndSend(m)
}

// ── Templated emails ──────────────────────────────────────────────────────────

func (s *Service) SendComplaintReceived(to, name, ref, frontendURL string) {
	body := fmt.Sprintf(`
<h2>Complaint Received — %s</h2>
<p>Dear %s,</p>
<p>Your complaint has been submitted successfully. Our team will review it and get back to you shortly.</p>
<p><strong>Reference Number:</strong> %s</p>
<p><a href="%s/complaints">Track your complaint →</a></p>
<hr><p style="color:#888;font-size:12px">University Complaints Portal</p>
`, ref, name, ref, frontendURL)
	if err := s.Send(to, "Complaint Received — "+ref, body); err != nil {
		log.Printf("email error: %v", err)
	}
}

func (s *Service) SendStatusChanged(to, name, ref, newStatus, frontendURL string) {
	body := fmt.Sprintf(`
<h2>Complaint Status Update — %s</h2>
<p>Dear %s,</p>
<p>The status of your complaint <strong>%s</strong> has been updated to: <strong>%s</strong>.</p>
<p><a href="%s/complaints">View your complaint →</a></p>
<hr><p style="color:#888;font-size:12px">University Complaints Portal</p>
`, ref, name, ref, newStatus, frontendURL)
	if err := s.Send(to, fmt.Sprintf("Complaint %s — Status: %s", ref, newStatus), body); err != nil {
		log.Printf("email error: %v", err)
	}
}

func (s *Service) SendAdminAssigned(to, adminName, ref, frontendURL string) {
	body := fmt.Sprintf(`
<h2>New Complaint Assigned — %s</h2>
<p>Dear %s,</p>
<p>A complaint has been assigned to you: <strong>%s</strong>.</p>
<p><a href="%s/admin/complaints">View in admin portal →</a></p>
<hr><p style="color:#888;font-size:12px">University Complaints Portal</p>
`, ref, adminName, ref, frontendURL)
	if err := s.Send(to, "New Complaint Assigned — "+ref, body); err != nil {
		log.Printf("email error: %v", err)
	}
}
