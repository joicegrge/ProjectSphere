# ProjectSphere: Team and Resource Management Platform

[![CI](https://github.com/joicegrge/ProjectSphere/actions/workflows/ci.yml/badge.svg)](https://github.com/joicegrge/ProjectSphere/actions/workflows/ci.yml)

A multi-tenant SaaS application where organizations manage their projects, teams and daily tasks in
one place. Many organizations share the same platform, and each one sees only its own data.

**Contents:** [About](#about-the-project) · [Roles](#roles-and-user-flow) · [Features](#features) ·
[Tech stack](#tech-stack) · [Frontend](#frontend) · [Backend](#backend) · [Database](#database) ·
[Architecture](#application-architecture-diagram) · [Security](#security-and-tenant-isolation) ·
[API](#api) · [How to run](#how-to-run) · [Testing](#testing-and-ci) ·
[Requirements](#requirements-checklist)

## About the project

**The problem.** Teams often coordinate work across spreadsheets, emails and chat messages. Nobody has
one clear view of who owns what, what is late, or how a project is going.

**The solution.** ProjectSphere gives each organization its own secure workspace to plan projects,
assign tasks, track deadlines, discuss work, share files and follow progress.

- One place for projects, teams, tasks and related documents
- Clear ownership, priority, status and due date for every task
- A dashboard with progress, finished work and overdue tasks
- Role-based access, and strict separation between customer organizations

## Roles and user flow

Everybody signs in on the same login page. The server recognises the role and opens the matching area.
Nobody can choose or change their organization: the server takes it from the signed-in account.

| Role | What they do |
|---|---|
| **Super Admin** (platform) | registers organizations, activates and deactivates them, sees all organizations with their contacts and status, manages platform settings and activity. Reads an organization's data only after that organization approves a time-limited support request |
| **Organization Admin** | manages the company profile, users, roles and permissions, sees all projects and the audit log |
| **Project Manager** | creates projects, adds members, creates and assigns tasks, follows progress |
| **Team Member** | sees assigned tasks, updates their status, comments and uploads files |

## Features

| Module | What it does |
|---|---|
| **Sign in and account** | login, logout, "remember me", own profile, change password |
| **Organizations** | register, activate and deactivate tenants, each with a unique code; platform totals |
| **Support access** | request, approve or reject, time limit, early end, every view recorded |
| **Users and permissions** | add, edit, activate and deactivate users, reset passwords, switch permissions per role |
| **Projects** | create, edit, delete, dates, priority, status, manager and members, progress |
| **Tasks and My tasks** | create, assign, due date, priority, status, overdue marking |
| **Comments and files** | discussion on each task; secure upload and download |
| **Notifications** | alerts for assignments, status changes, comments, new project members and support access requests and decisions (the Super Admin too), with an unread counter |
| **Audit log** | who did what, filtered by kind of activity |
| **Dashboard** | counts, task status summary, active projects, overdue tasks, recent activity |
| **Lists** | search, filters, sorting and pagination, all done by the server |

## Extra features by Joice George

| Feature | Asked for in the assessment? |
|---|---|
| Change your own password and edit your profile | No, it asks for the current user's profile |
| Password reset, by the Organization Admin for users and by the Super Admin for administrators | No |
| Login attempt limit to stop password guessing | No |
| Real logout: the old token stops working after logout, password change or deactivation | Partly, it asks for login and logout |
| Remember me on the login page | No |
| Support access with approve, reject, revoke, a time limit and a record of every view | Partly, it asks for explicit authorization |
| Alerts about support access for the administrator and the Super Admin | Partly, it asks for in-app notifications |
| Sample users command, so others can try the application quickly | No |

## Tech stack

| Layer | Technology |
|---|---|
| Frontend | Angular 22, TypeScript, SCSS, signals, RxJS, reactive forms |
| Backend | Go 1.27, Gin (REST API), Ent (ORM) |
| Database | PostgreSQL 18, versioned SQL migrations (goose) |
| Security | JWT login tokens, bcrypt password hashing, role-based access control |
| API documentation | OpenAPI / Swagger |
| Testing | Go tests on a real PostgreSQL, Vitest, Playwright |
| DevOps | Docker, Docker Compose, Nginx, GitHub Actions |

## Frontend

The Angular app lives in [`frontend/`](frontend).

```
src/app/
  core/       models, services, guards, interceptor, list loading
  shared/     reusable table, pagination, dialogs, form field, status badge, toasts
  layout/     sidebar, header and the role-based menu
  features/   one folder per page or module
src/styles/   design tokens and shared styles
```

- **Standalone components** in a feature-based structure, each page **lazy loaded**
- **Route guards** by role and by permission; the menu follows the same rules
- **Reactive forms** with validation, and **typed models** for all API data
- **Services** make every API call; an **HTTP interceptor** adds the login token and turns failures
  into one error shape
- **Signals** hold the state, **RxJS** handles requests (an old answer never replaces a newer one)
- Every data page handles **loading, error, empty and success**
- **Responsive** layout for desktop, tablet and phone

## Backend

The Go API lives in [`backend/`](backend).

```
handler     reads the request, writes the response
  service     business rules and permissions
    repository  database queries, always filtered by organization
      Ent -> PostgreSQL
```

| Folder | Holds |
|---|---|
| `cmd/` | the API, migration and sample-data programs, and the server for the end-to-end test |
| `internal/server`, `middleware` | routes; login, role checks, logging and error handling |
| `internal/handlers`, `services`, `repositories` | the three layers |
| `internal/dto` | request and response shapes |
| `internal/security`, `storage` | passwords and tokens; uploaded files |
| `ent/schema`, `migrations` | tables and SQL migrations |

Requests are validated before use, errors are answered in one place with the correct HTTP status, logs
are structured, actions that change several tables run in a **transaction**, and all settings come
from the environment.

## Database

The main tables are organizations (tenants), users, role permissions, projects, project members, tasks,
comments, attachments, notifications, audit logs, support access grants and platform settings. Foreign
keys, check constraints and indexes are part of the migrations.

### Database ER diagram

See [docs/er-diagram.md](docs/er-diagram.md).

## Application architecture diagram

How a request travels through the application:

```mermaid
flowchart TB
    user(["Browser: desktop, tablet or phone"])

    subgraph front["Frontend: Angular"]
        direction TB
        pages["Pages and shared components"]
        guards["Route guards"]
        services["Services"]
        interceptor["HTTP interceptor: adds the token, handles errors"]
        guards --> pages --> services --> interceptor
    end

    proxy["Nginx in Docker, Angular dev server locally"]

    subgraph back["Backend: Go and Gin"]
        direction TB
        middleware["Middleware: logging, errors, login, role and organization"]
        handlers["Handlers: read the request, write the response"]
        business["Services: business rules and permissions"]
        repos["Repositories: queries filtered by organization"]
        ent["Ent ORM"]
        middleware --> handlers --> business --> repos --> ent
    end

    db[("PostgreSQL")]
    files[("File storage for uploads")]

    user --> front
    front -- "REST and JSON under /api/v1, with JWT" --> proxy
    proxy --> middleware
    ent --> db
    business --> files
```

How Docker Compose runs it:

```mermaid
flowchart LR
    browser(["Browser"]) -- "port 8081" --> web["web: Nginx with the built Angular app"]
    web -- "/api" --> api["api: Go server"]
    api --> db[("db: PostgreSQL")]
    api --> uploads[("uploads volume")]
    db --> data[("db-data volume")]
    migrate["migrate: runs once, before the api starts"] --> db
```

Only the `web` container is reachable from outside. The API and the database stay on Docker's private
network.

## Security and tenant isolation

**Tenant isolation**

- The organization ID comes only from the signed-in account on the server, never from the request
- Every query on organization data filters by it
- A record of another organization answers **404**, so its existence is not revealed
- People see only the projects they manage or belong to; the Organization Admin sees all of their own

**Access control**

- Every protected endpoint checks the role on the server. Hiding a button is only for convenience
- Permissions an administrator can switch are read from the database on every request
- A task's assignee may always change its status; other changes need a permission

**Passwords and sessions**

- Passwords: at least 8 characters with a letter and a number, stored as bcrypt hashes
- A forgotten password is reset by the organization's administrator. For an administrator, the Super
  Admin can set a temporary password, which is recorded in the organization's history
- Login is limited to 5 attempts per account and 50 per address in 15 minutes
- Deactivating a user or organization, or changing a password, ends old sessions

**File uploads**

- The user's file name is never used as a path
- Only allowed file types, and the content must match the type
- The size limit is a platform setting, enforced while the file is written
- Downloads need permission to see the task, and are sent as "save only"

## API

REST with JSON, under `/api/v1`.

| Group | Paths |
|---|---|
| Sign in and account | `/auth/*`, `/public/info` |
| Platform (Super Admin) | `/platform/tenants`, `/platform/settings`, `/platform/activity`, `/platform/support-access` |
| Organization | `/organization`, `/users`, `/people`, `/permissions`, `/support-access` |
| Work | `/projects`, `/tasks`, `/tasks/{id}/comments`, `/tasks/{id}/attachments` |
| Overview | `/dashboard`, `/notifications`, `/audit-logs` |
| Health | `/health`, `/health/ready` |

With the API running locally, the interactive documentation is at
http://localhost:8080/swagger/index.html (switched off in production, including Docker). The same
content is in [swagger.yaml](backend/apidocs/swagger.yaml).

![Swagger API documentation](docs/screenshots/25-swagger-overview.png)

<details>
<summary>More endpoints</summary>

![Swagger endpoints](docs/screenshots/26-swagger-endpoints.png)

</details>

## How to run

### Option 1: with Docker

The easiest way. You only need [Docker Desktop](https://www.docker.com/products/docker-desktop/). Go,
Node.js and PostgreSQL do not have to be installed. The steps are for Windows.

1. **Install Docker Desktop and open it.** Wait until it says it is running. Restart the computer if it
   asks you to.
2. **Download the project.** On the GitHub page, click the green **Code** button, then **Download ZIP**,
   and extract the ZIP file.
3. **Open a terminal in the project folder.** Open the extracted folder that contains
   `docker-compose.yml`, click the address bar, type `powershell` and press Enter.
4. **Create the settings file.** Run this and click **Yes** to create the file:
   ```
   notepad .env
   ```
   Paste these three lines, save and close Notepad:
   ```
   DB_PASSWORD=mydbpassword123
   JWT_SECRET=type40ormorerandomlettersandnumbershere12345
   SEED_PASSWORD=Welcome123
   ```
   You make up these values yourself. Use only letters and numbers. `DB_PASSWORD` protects the new
   database, `JWT_SECRET` keeps logins from being faked, and `SEED_PASSWORD` is the password you will
   type on the login page (at least 8 characters, with a letter and a number).
5. **Start the application.** The first time needs internet and takes several minutes:
   ```
   docker compose up --build -d
   ```
6. **Create the sample users.** The new database is empty, so without this step nobody can sign in.
   Run it once, in the same terminal:
   ```
   docker compose --profile sample run --rm seed
   ```
7. **Sign in.** Open http://localhost:8081 and use:

   | Email | Password |
   |---|---|
   | `admin@acme.test` | your `SEED_PASSWORD` |

   Other roles are listed under [Sample users](#sample-users).

**To stop it:** `docker compose down`. Your data is kept.
**To start it again:** open Docker Desktop and repeat steps 3 and 5.

### Option 2: without Docker

Needs Go 1.27, Node.js 24 or newer with npm, and PostgreSQL 18.

1. Create the database and `backend/.env` by following
   [docs/database-setup.md](docs/database-setup.md).
2. Create the tables, load the sample users and start the API:
   ```
   cd backend
   go run ./cmd/migrate up
   go run ./cmd/seed
   go run ./cmd/api
   ```
3. In a second terminal, start the app:
   ```
   cd frontend
   npm install
   npm start
   ```
4. Open http://localhost:4200.

### Configuration

Read from `backend/.env` or from environment variables.

| Variable | Default | Purpose |
|---|---|---|
| `APP_ENV` | `development` | `development`, `test` or `production` |
| `PORT` | `8080` | port of the API |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `DATABASE_URL` | required | PostgreSQL connection |
| `JWT_SECRET` | required | signs the login tokens, at least 32 characters |
| `UPLOAD_DIR` | `uploads` | folder for uploaded files |
| `TRUSTED_PROXIES` | none | proxies that may report the visitor's IP address |
| `TEST_DATABASE_URL` | none | separate database for tests |
| `SEED_PASSWORD` | none | password of the sample users, development only |

### Sample users

All use `SEED_PASSWORD`. No sample projects or tasks are created.

| Role | Acme Technologies | Globex Solutions |
|---|---|---|
| Organization Admin | `admin@acme.test` | `admin@globex.test` |
| Project Manager | `manager@acme.test` | `manager@globex.test` |
| Team Member | `priya@acme.test`, `arjun@acme.test` | `nikhil@globex.test` |

The Super Admin is `superadmin@projectsphere.test` and belongs to no organization.

## Testing and CI

| Tests | What they cover | Command |
|---|---|---|
| Backend | unit, API, permission and tenant isolation tests on a real PostgreSQL | `cd backend` then `go test ./...` |
| Frontend | 139 tests of components, pages and forms | `cd frontend` then `npm test -- --watch=false` |
| End to end | a manager and a team member complete a task together in a browser | `cd frontend` then `npm run e2e` |

Database tests need `TEST_DATABASE_URL`. The end-to-end test uses its own area of the test database, and
uses Microsoft Edge on a local computer.

On every push, [GitHub Actions](.github/workflows/ci.yml) runs four jobs: **Backend** (formatting, vet,
tests), **Frontend** (formatting, tests, build), **End to end** and **Docker** (image build).

![CI pipeline with all four jobs passed](docs/screenshots/ci-passed.png)

## Screenshots

Select a role to see its screens.

<details>
<summary><b>Sign in</b> (1)</summary>

**Sign-in page with validation**

![Sign-in page with validation](docs/screenshots/01-login.png)

</details>

<details>
<summary><b>Super Admin</b> (6)</summary>

**Platform dashboard**

![Platform dashboard](docs/screenshots/02-platform-dashboard.png)

**Register an organization**

![Register an organization](docs/screenshots/03-register-organization.png)

**Platform settings**

![Platform settings](docs/screenshots/04-platform-settings.png)

**Platform activity**

![Platform activity](docs/screenshots/05-platform-activity.png)

**Request support access**

![Request support access](docs/screenshots/06-request-support-access.png)

**Support requests**

![Support requests](docs/screenshots/07-support-requests.png)

</details>

<details>
<summary><b>Organization Admin</b> (6)</summary>

**A support request waiting for approval**

![A support request waiting for approval](docs/screenshots/08-support-approval-pending.png)

**Approve for a limited time**

![Approve for a limited time](docs/screenshots/09-approve-support-access.png)

**Add a user**

![Add a user](docs/screenshots/10-add-user.png)

**Roles and permissions**

![Roles and permissions](docs/screenshots/11-roles-and-permissions.png)

**Organization profile**

![Organization profile](docs/screenshots/12-organization-profile.png)

**Audit log**

![Audit log](docs/screenshots/20-audit-log.png)

</details>

<details>
<summary><b>Project Manager</b> (5)</summary>

**New project**

![New project](docs/screenshots/13-new-project.png)

**Project details and members**

![Project details and members](docs/screenshots/14-project-detail.png)

**New task**

![New task](docs/screenshots/15-new-task.png)

**Task list**

![Task list](docs/screenshots/16-task-list.png)

**Dashboard**

![Dashboard](docs/screenshots/19-manager-dashboard.png)

</details>

<details>
<summary><b>Team Member</b> (3)</summary>

**Dashboard**

![Dashboard](docs/screenshots/17-team-member-dashboard.png)

**Task with comments and files**

![Task with comments and files](docs/screenshots/18-task-comments-and-files.png)

**Notifications**

![Notifications](docs/screenshots/21-notifications.png)

</details>

<details>
<summary><b>Mobile view</b> (3)</summary>

**Sign-in on a phone**

![Sign-in on a phone](docs/screenshots/22-mobile-login.png)

**Dashboard on a phone**

![Dashboard on a phone](docs/screenshots/23-mobile-dashboard.png)

**Menu on a phone**

![Menu on a phone](docs/screenshots/24-mobile-menu.png)

</details>

## Requirements checklist

| Requirement | Status | Where |
|---|---|---|
| Tenant registration, unique identification, activation | Done | Super Admin → Organizations |
| Login and logout, password hashing, JWT, profile | Done | `services/auth.go`, `services/account.go` |
| Four-role access control | Done | `middleware/`, `services/authorizer.go` |
| Tenant isolation on every tenant record and API | Done | `repositories/`, tests in `internal/server` |
| Project and task management with members and assignment | Done | Projects, Tasks, My tasks |
| Comments, secure files, notifications, audit log | Done | task page, Notifications, Audit log |
| Dashboard from database records | Done | Dashboard |
| Search, filtering, sorting, pagination | Done | list pages |
| Angular structure, guards, forms, interceptor, states, responsive | Done | [Frontend](#frontend) |
| Layered Go backend, validation, transactions, logging, health | Done | [Backend](#backend) |
| OpenAPI / Swagger documentation | Done | [API](#api) |
| Unit, integration, security, Angular and end-to-end tests | Done | [Testing](#testing-and-ci) |
| Dockerfiles, Docker Compose, CI pipeline | Done | [How to run](#how-to-run), `.github/workflows/` |
| Database ER diagram and migrations | Done | [docs/er-diagram.md](docs/er-diagram.md), `backend/migrations` |
| Application architecture diagram | Done | [Architecture](#application-architecture-diagram) |
| Screenshots of every module | Done | [Screenshots](#screenshots) |
| Demo video (5 to 10 minutes) | Done | Submitted with the project |

## Documentation

- [docs/requirements.md](docs/requirements.md): requirements and progress
- [docs/database-setup.md](docs/database-setup.md): database setup
- [docs/er-diagram.md](docs/er-diagram.md): database design
- [AGENTS.md](AGENTS.md) and [skills](skills): conventions, security rules and task guides
