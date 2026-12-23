# ProjectSphere: project guide

Rules for everyone who works on this repository.

ProjectSphere is a multi-tenant project and task management platform. Many
organizations share one application, and no organization may ever see another's data.

- Requirements and progress: [docs/requirements.md](docs/requirements.md)
- Setup: [README.md](README.md)

## Stack (fixed by the assessment, do not replace)

Angular, TypeScript, SCSS, Go, Gin, Ent, PostgreSQL.

## Structure

```
backend/
  cmd/api/               entry point, wiring only
  cmd/migrate/           applies and creates migrations
  cmd/seed/              sample organizations and users (no projects or tasks)
  internal/
    config/              environment settings
    logger/              structured logging
    database/            PostgreSQL connection, transactions, migrator
    domain/              roles, statuses, priorities and permissions
    security/            password hashing, login tokens, login limit
    testdb/              real, empty database for each test
    server/              router: every URL is listed here
    middleware/          code that runs around every request
    handlers/            HTTP: read request, call service, write response
    services/            business rules and permissions
    repositories/        Ent database queries
    dto/                 JSON request and response shapes
    apperror/            errors that are safe to show to clients
  ent/schema/            database tables (the rest of ent/ is generated)
  migrations/            versioned SQL files
  apidocs/               generated Swagger documentation
frontend/src/
  app/core/              app-wide models, services, guards, interceptors
  app/shared/            reusable components
  app/layout/            shell (sidebar and header) and the menu in navigation.ts
  app/features/          one folder per page or module
  styles/_tokens.scss    colours and spacing
  styles/_controls.scss  shared look of buttons, fields and messages
  styles/_surfaces.scss  cards, grids and helpers
skills/                  step-by-step guides for common tasks
docs/                    requirements, setup, diagrams
```

## Security rules (never break these)

1. The tenant ID comes only from the authenticated user on the server. Never read
   it from a URL, query, header or request body.
2. Every query on tenant data filters by tenant ID in the repository.
3. A record of another tenant returns 404, not 403, so its existence stays hidden.
4. Every protected endpoint checks the role on the backend. Hiding a button in
   Angular is only for convenience.
5. A Super Admin manages tenants but cannot read their business records unless
   support access was explicitly authorized. The tenant then comes from the approved
   request (`SupportService.View`), is time-limited, and every view is recorded.
   The one exception: a Super Admin may reset the password of an Organization Admin.
6. Never log or commit passwords, tokens or connection strings.

## Backend rules

- Requests flow one way: handler -> service -> repository -> Ent.
- Handlers report failures with `c.Error(err)`. Only `middleware/errors.go`
  writes error responses.
- Get the tenant only with `middleware.CurrentTenantID(c)`. Register tenant routes on
  `tenantArea` and Super Admin routes on `platform` in `router.go`.
- List endpoints: `dto.PageQuery`, a maximum page size, and sorting only through an
  allow-list of columns (see `tenantSortColumns`).
- Every query and update on a tenant's users or records filters by the tenant ID, and a
  record of another tenant answers 404. An action that could lock the organization out
  (own role, own status) is refused.
- Alerts are found by their user, and also by tenant for organization members. A platform
  user's alerts are about several organizations, so only the user ID limits them.
- Records that only some users may see (projects, tasks) are limited in the query itself, in
  a scope such as `ProjectScope`, so an invisible record answers 404. Changing one is checked
  in this order: visible (404), allowed for this record (403), has the permission (403).
- The person a task is assigned to may always change its status. Every other change of a
  task needs a permission. Filters such as `mine=true` take the user from the login, never
  from the request.
- Permissions that an administrator can switch (`domain.Permission`) are checked with
  `Authorizer` on every request. They are never read from the token.
- Rows that two people can change at once are changed with a condition, such as
  `WHERE status = 'pending'`, and the service checks how many rows changed.
- Use `apperror` for expected failures. Any other error becomes a generic 500.
- Use `database.WithTx` when one action writes to more than one table.
- After changing `ent/schema`: run `go generate ./ent`, then
  `go run ./cmd/migrate diff NAME`, and review the SQL file before applying it.

## Frontend rules

- Standalone components, signals for state, reactive forms for input.
- Pages are lazy loaded in `app.routes.ts`.
- Components never call `HttpClient` directly. They use a service.
- Failed requests arrive as an `ApiError` from the interceptor. Show `error.message`.
- Alerts are sent with `notify(...)` inside the transaction of the action. Never tell people about
  their own action.
- Protect pages with `allowRoles(...)` or `allowPermission(...)`, with the same rule
  in `layout/navigation.ts`.
- Use the `shared/` components: `DataTable` for lists, `FormField` and
  `controlError` for forms, `ConfirmDialog` before risky actions, `ToastService` for
  results, `StatusBadge` for statuses.
- Every page that loads data handles loading, error, empty and success.
- Lists use `listLoader` (state, paging, stale answers), `DataTable` and `Pagination`.
  Searching, sorting and paging are done by the backend. A list that depends on its inputs
  starts in `ngOnInit` with `{ autoLoad: false }`, because inputs are unknown in the constructor.
- A `<form>` needs `[formGroup]`. Without it, the submit button reloads the page.
- `inject()` only works while a component is being created. Inject services as fields,
  never inside `computed()`, an event handler or a callback.
- Table cells with several lines need one wrapper element, or they break on phones.
- Tests that open a dialog call `stubDialogElement()` first.
- Show buttons from the `access` flags of the server or `SessionService.can(...)`, never
  from a guess. The server checks again.
- Use the variables in `_tokens.scss`. Never hard-code a colour.

## Comments

Say what a block is for and why it exists. Do not repeat what the code already says.

## Commands

| Task | Folder | Command |
|---|---|---|
| Run API | backend | `go run ./cmd/api` |
| Apply migrations | backend | `go run ./cmd/migrate up` |
| Load sample users | backend | `go run ./cmd/seed` |
| Update Swagger | backend | `go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -q -g cmd/api/main.go -d ./ -o apidocs --exclude ent,migrations --parseInternal` |
| Test API | backend | `go vet ./...` then `go test ./...` |
| Format API | backend | `gofmt -w .` |
| Run app | frontend | `npm start` |
| Test app | frontend | `npm test -- --watch=false` |
| Build app | frontend | `npm run build` |
| Format app | frontend | `npm run format` |
| End-to-end test | frontend | `npm run e2e` |

## Definition of done

Both sides work together, tests pass, code is formatted, the checklist in
`docs/requirements.md` is updated, and the
work is committed with a clear message such as `feat(auth): add login endpoint`.
