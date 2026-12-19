# Requirements checklist

Everything the assessment asks for, and the part that delivers it. A box is ticked
only when the feature works and was tested.

## Part 0: Setup
- [x] Go + Gin server with layered folders
- [x] Angular app with standalone components, feature folders and lazy loading
- [x] Health-check endpoint
- [x] Centralized error handling, structured logging, environment configuration
- [x] Connected to the local PostgreSQL

## Part 1: Database
- [x] Ent schemas with relationships, foreign keys, constraints and indexes
- [x] Versioned migrations
- [x] Seed data
- [x] ER diagram

## Part 2: Authentication and security (backend)
- [x] Secure password hashing
- [x] Login, logout and JWT authentication
- [x] Current-user profile
- [x] Four roles: Super Admin, Organization Admin, Project Manager, Team Member
- [x] Tenant taken only from the authenticated server-side context
- [x] Deactivated tenants and users lose access
- [x] Security tests for roles and tenant isolation (extended in every later part)
- [x] OpenAPI/Swagger documentation started

## Part 3: Login page
- [x] One common login page with a validated reactive form
- [x] HTTP interceptor for JWT and common errors
- [x] Route guards and redirect by role

## Part 4: Layout and shared components
- [x] Role-based navigation for the Admin and Tenant areas
- [x] Reusable tables, forms, dialogs, status indicators and notifications
- [x] Responsive on desktop, tablet and mobile

## Part 5: Super Admin
- [x] Dashboard with the total number of tenants
- [x] Tenant list with name, contact details and status
- [x] Register tenants with a unique identifier
- [x] Activate and deactivate tenants
- [x] Platform settings and overall activity
- [x] No access to tenant records without explicitly authorized support access

## Part 6: Organization and users
- [x] Company profile
- [x] Add, edit, activate and deactivate users
- [x] Assign roles and manage permissions

## Part 7: Projects
- [x] Create, read, update and delete
- [x] Dates, priority and status
- [x] Project manager and members
- [x] Search, filter, sort and pagination

## Part 8: Tasks and My Tasks
- [ ] Create, read, update and delete
- [ ] Assignment, priority, status and due date
- [ ] Team Members see their tasks and update the status
- [ ] Search, filter, sort and pagination

## Part 9: Comments and attachments
- [ ] Task comments
- [ ] Secure upload and download

## Part 10: Notifications and audit logs
- [ ] In-app task and project notifications
- [ ] Audit log visible only to authorized users

## Part 11: Tenant dashboard
- [ ] Project and task counts and status summaries from the database
- [ ] Recent activity and overdue tasks
- [ ] Project progress and reports limited to the tenant

## Part 12: Quality and DevOps
- [ ] Unit and integration tests for core logic and APIs
- [ ] Angular tests for key components and forms
- [ ] At least one end-to-end workflow
- [ ] Dockerfiles and Docker Compose
- [ ] CI pipeline (GitHub Actions)

## Part 13: Submission
- [ ] Repository with meaningful commits
- [ ] Application architecture diagram
- [ ] Complete API documentation
- [ ] Test results and screenshots of every module
- [ ] Demo video, 5 to 10 minutes
- [ ] Complete README
- [ ] Project explanation PDF for the technical discussion
- [ ] Submitted within 3 days of the start time
