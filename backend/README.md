# University Complaints Portal — Backend API

Go + Gin REST API with PostgreSQL. Full complaint lifecycle management for students and admins.

---

## Tech Stack

| Layer | Choice | Reason |
|---|---|---|
| Language | Go 1.22 | Fast, small binary, great concurrency |
| Framework | Gin | Fastest Go HTTP router, minimal overhead |
| ORM | GORM + pgx | Clean migrations, preloads, soft deletes |
| Auth | JWT (HS256) + refresh tokens | Stateless, easy to integrate with any frontend |
| Database | PostgreSQL 16 | ACID, JSONB, full-text search ready |
| Email | gomail v2 (SMTP) | Simple, no vendor lock-in |
| Container | Docker multi-stage | ~15 MB final image |

---

## Quick Start

### 1. Prerequisites
- Go 1.22+
- Docker & Docker Compose

### 2. Clone and configure

```bash
git clone https://github.com/university/complaints-portal
cd complaints-portal
cp .env.example .env
# Edit .env — at minimum change JWT_SECRET
```

### 3. Start with Docker (recommended)

```bash
make docker-up
# API:     http://localhost:8080
# DB UI:   http://localhost:8081  (Adminer)
```

### 4. Start locally (dev)

```bash
# Requires a running Postgres on localhost:5432
make run
```

### 5. Seed credentials

| Role | Email | Password |
|---|---|---|
| Student | alice.mwangi@student.university.ac | Password123! |
| Student | brian.ochieng@student.university.ac | Password123! |
| Dept Admin (CS) | admin.cs@university.ac | Admin123! |
| Dept Admin (Finance) | admin.finance@university.ac | Admin123! |
| Super Admin | superadmin@university.ac | SuperAdmin123! |
| Sys Admin | sysadmin@university.ac | SysAdmin123! |

---

## Database Schema (ERD)

```
┌─────────────────────────────────────────────────────────────────────┐
│                        COMPLAINTS PORTAL                            │
└─────────────────────────────────────────────────────────────────────┘

 departments                   users
 ──────────────                ──────────────────────────────
 id          UUID PK           id             UUID PK
 name        VARCHAR UNIQUE    email          VARCHAR UNIQUE
 code        VARCHAR UNIQUE    password_hash  VARCHAR
 description TEXT              first_name     VARCHAR
 is_active   BOOLEAN           last_name      VARCHAR
 created_at  TIMESTAMPTZ       student_id     VARCHAR UNIQUE (nullable)
 updated_at  TIMESTAMPTZ       role           ENUM(student|dept_admin|
 deleted_at  TIMESTAMPTZ                           super_admin|sys_admin)
                               department     VARCHAR (FK name→dept)
                               phone_number   VARCHAR
                               is_active      BOOLEAN
                               last_login_at  TIMESTAMPTZ
                               email_verified BOOLEAN
                               created_at     TIMESTAMPTZ
                               updated_at     TIMESTAMPTZ
                               deleted_at     TIMESTAMPTZ

 complaints
 ──────────────────────────────────────────────────────
 id                  UUID PK
 reference_number    VARCHAR UNIQUE          ← UNI-2025-0001
 title               VARCHAR
 description         TEXT
 category            ENUM(academic|financial|facilities|
                          staff_conduct|harassment_discrimination|other)
 status              ENUM(submitted|under_review|pending_info|
                          escalated|resolved|closed)
 is_urgent           BOOLEAN
 is_anonymous        BOOLEAN (Phase 2)
 student_id          UUID FK → users
 assigned_to_id      UUID FK → users (nullable)
 department_id       UUID FK → departments (nullable)
 resolved_at         TIMESTAMPTZ
 closed_at           TIMESTAMPTZ
 satisfaction_rating INT (1-5)
 satisfaction_note   TEXT
 created_at          TIMESTAMPTZ
 updated_at          TIMESTAMPTZ
 deleted_at          TIMESTAMPTZ

 comments                          attachments
 ─────────────────────────────     ──────────────────────────────
 id            UUID PK             id            UUID PK
 complaint_id  UUID FK →           complaint_id  UUID FK → complaints
               complaints          uploader_id   UUID FK → users
 author_id     UUID FK → users     file_name     VARCHAR
 body          TEXT                storage_path  VARCHAR (internal)
 is_internal   BOOLEAN             public_url    VARCHAR
 is_admin_reply BOOLEAN            content_type  VARCHAR
 created_at    TIMESTAMPTZ         size_bytes    BIGINT
 updated_at    TIMESTAMPTZ         created_at    TIMESTAMPTZ
 deleted_at    TIMESTAMPTZ

 audit_logs                        notifications
 ─────────────────────────────     ──────────────────────────────
 id            SERIAL PK           id            UUID PK
 complaint_id  UUID FK →           user_id       UUID FK → users
               complaints          complaint_id  UUID FK (nullable)
 actor_id      UUID FK → users     type          ENUM(status_change|
 action        VARCHAR                           new_response|assigned|
 old_value     VARCHAR                           escalated|new_complaint|
 new_value     VARCHAR                           follow_up)
 note          TEXT                title         VARCHAR
 created_at    TIMESTAMPTZ         body          TEXT
                                   is_read       BOOLEAN
 refresh_tokens                    read_at       TIMESTAMPTZ
 ─────────────────────────────     created_at    TIMESTAMPTZ
 id            SERIAL PK
 user_id       UUID FK → users
 token         VARCHAR UNIQUE
 expires_at    TIMESTAMPTZ
 created_at    TIMESTAMPTZ
```

---

## API Reference

All endpoints prefixed with `/api/v1`. Protected routes require:
```
Authorization: Bearer <access_token>
```

### Authentication

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | /auth/register | ❌ | Register student account |
| POST | /auth/login | ❌ | Login, get access + refresh tokens |
| POST | /auth/refresh | ❌ | Rotate refresh token |
| POST | /auth/logout | ❌ | Invalidate refresh token |
| GET | /auth/me | ✅ | Get own profile |

### Complaints

| Method | Path | Roles | Description |
|---|---|---|---|
| POST | /complaints | student | Submit a new complaint |
| GET | /complaints | all | List complaints (scoped by role) |
| GET | /complaints/stats | admin+ | Aggregated statistics |
| GET | /complaints/:id | all | Get single complaint |
| PATCH | /complaints/:id/status | dept_admin+ | Update status |
| PATCH | /complaints/:id/assign | super_admin+ | Assign to admin |
| POST | /complaints/:id/close | student | Confirm resolution + rating |

### Comments

| Method | Path | Roles | Description |
|---|---|---|---|
| GET | /complaints/:id/comments | all | List comments (internal hidden for students) |
| POST | /complaints/:id/comments | all | Add comment or internal note |
| DELETE | /complaints/:id/comments/:cid | super_admin+ | Delete comment |

### Users

| Method | Path | Roles | Description |
|---|---|---|---|
| GET | /users | admin+ | List users |
| GET | /users/:id | all | Get user (students: own only) |
| PATCH | /users/:id | all | Update profile |
| POST | /users/:id/change-password | all | Change password |

### Notifications

| Method | Path | Description |
|---|---|---|
| GET | /notifications | List notifications (pass `?unread_only=true`) |
| PATCH | /notifications/:id/read | Mark one as read |
| POST | /notifications/read-all | Mark all as read |

### Misc

| Method | Path | Description |
|---|---|---|
| GET | /health | Health + DB ping check |
| GET | /departments | List departments |
| POST | /departments | Create department (super_admin+) |

---

## Example Requests

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice.mwangi@student.university.ac","password":"Password123!"}'
```

### Submit Complaint
```bash
curl -X POST http://localhost:8080/api/v1/complaints \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Missing exam results for CS301",
    "description": "I sat the final exam on 10 June but results are not showing on the portal after 2 weeks.",
    "category": "academic",
    "is_urgent": false
  }'
```

### Admin Update Status
```bash
curl -X PATCH http://localhost:8080/api/v1/complaints/<id>/status \
  -H "Authorization: Bearer <admin_token>" \
  -H "Content-Type: application/json" \
  -d '{"status":"under_review","note":"Checking with the examinations office"}'
```

### List with Filters
```bash
GET /api/v1/complaints?status=submitted&category=academic&is_urgent=true&page=1&page_size=10&sort_by=created_at&sort_dir=desc
```

---

## Complaint Status Flow

```
SUBMITTED ──▶ UNDER_REVIEW ──▶ RESOLVED ──▶ CLOSED (by student)
    │               │
    │               ▼
    │         PENDING_INFO (more info needed from student)
    │               │
    └───────────────▶ ESCALATED ──▶ RESOLVED ──▶ CLOSED
```

---

## Hosting Recommendations

### Best Option: Railway (Recommended for this project)

Railway is the easiest production deployment for a Go + Postgres stack:

1. Push to GitHub
2. Create new Railway project → Deploy from GitHub repo
3. Add a Postgres plugin (one click)
4. Set environment variables from `.env.example`
5. Railway auto-detects Go, builds the Dockerfile, sets `DATABASE_URL` automatically

**Cost:** ~$5/month (Hobby plan). **Zero config.** Custom domain included.

```bash
# Install Railway CLI
npm i -g @railway/cli
railway login
railway up
```

### Alternative: Render

Similar to Railway, great free tier:
- New Web Service → connect GitHub repo → select Docker runtime
- Add Postgres database → copy internal URL to `DATABASE_URL`
- Free tier spins down after inactivity (use Hobby $7/mo to avoid)

### Alternative: Fly.io

Best for production at scale:
```bash
fly launch           # auto-detects Dockerfile
fly postgres create  # managed Postgres
fly secrets set DATABASE_URL=<connection_string> JWT_SECRET=<secret>
fly deploy
```

### Self-hosted: Ubuntu VPS (DigitalOcean / Hetzner / Contabo)

```bash
# On server
docker compose up -d
# Point your domain's A record to the server IP
# Add Nginx reverse proxy + Let's Encrypt SSL
```

Hetzner CX21 (2 vCPU, 4GB RAM, €3.92/mo) is more than enough for a university deployment.

---

## Project Structure

```
complaints-portal/
├── cmd/server/main.go          ← entry point
├── internal/
│   ├── config/config.go        ← all env config
│   ├── database/database.go    ← connect + migrate + seed
│   ├── models/models.go        ← all GORM models + enums
│   ├── middleware/
│   │   ├── auth.go             ← JWT auth + role guards
│   │   └── logger.go           ← request logger + rate limiter
│   ├── handlers/
│   │   ├── auth.go             ← register/login/refresh/logout
│   │   ├── complaints.go       ← complaint CRUD + stats
│   │   ├── comments.go         ← complaint comments
│   │   └── users.go            ← user mgmt + notifications + departments
│   ├── email/email.go          ← SMTP email service
│   └── router/router.go        ← all routes wired up
├── .env.example
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── README.md
```
