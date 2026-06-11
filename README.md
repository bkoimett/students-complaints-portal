# University Student Complaints Portal

> A centralized system for students to submit complaints and for administrators to manage them efficiently.

## Overview

This portal solves the fragmented complaint-handling process in universities by providing a single, transparent platform. Students can submit complaints, track progress, and receive responses. Administrators get a dashboard to triage, assign, and resolve complaints with full audit trails.

## Features

### For Students
- Submit complaints with title, description, category, and attachments
- Track all complaints with real-time status updates
- Receive email notifications on status changes
- Add follow-up comments and rate resolutions

### For Administrators
- Central queue with filters (status, category, urgency, date)
- Update complaint status through defined workflow
- Add internal notes and student-facing responses
- Escalate complaints to Super Admin

### For Super Admins
- Full system overview with reporting dashboard
- Assign/reassign complaints to department admins
- Export data to CSV
- Reopen closed complaints

## Tech Stack

| Layer | Technology |
|-------|-------------|
| Frontend | React / Next.js |
| Backend | Node.js / Django / Laravel (TBD) |
| Database | PostgreSQL |
| Storage | AWS S3 / MinIO |
| Auth | University SSO (OAuth 2.0 / SAML) |
| Email | SendGrid / SMTP |

## Quick Start

```bash
# Clone the repository
git clone https://github.com/your-org/student-complaints-portal.git
cd student-complaints-portal

# Install dependencies (example for Node.js backend)
npm install

# Set up environment variables
cp .env.example .env
# Edit .env with your database, SSO, and email credentials

# Run database migrations
npm run migrate

# Start development server
npm run dev
```

## Status Workflow

```
Submitted → Under Review → [Pending Info] → Resolved → Closed
              ↓
         Escalated
```

## MVP Scope (8-10 weeks)

| Phase | Deliverables |
|-------|--------------|
| 1 | Auth + complaint submission |
| 2 | Admin dashboard + status updates |
| 3 | Notifications + student tracking |
| 4 | Reports + polish |
| 5 | UAT + launch |

## Success Metrics

| Metric | Target |
|--------|--------|
| Resolution time | < 5 business days |
| Student satisfaction | > 75% positive |
| Admin response rate | 100% |
| Uptime | > 99.5% |

## License

Proprietary — for internal university use only.

## Contact

Project lead: Koimett Benjamin · koimettb@gmail.com · Student Affairs Office
