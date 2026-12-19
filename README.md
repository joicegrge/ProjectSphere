# ProjectSphere

A multi-tenant platform where organizations manage their projects, teams and tasks,
with each organization's data kept separate.

**Stack:** Angular, TypeScript, SCSS, Go, Gin, Ent, PostgreSQL

> In development. Progress is tracked in [docs/requirements.md](docs/requirements.md).

## Prerequisites

- Go 1.27 or newer
- Node.js 26 and npm (the versions used for development)
- PostgreSQL 18

## Run locally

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

## Configuration

Settings are read from `backend/.env` or from environment variables.

| Variable | Default | Purpose |
|---|---|---|
| `APP_ENV` | `development` | `development`, `test` or `production` |
| `PORT` | `8080` | Port of the API |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `DATABASE_URL` | none, required | PostgreSQL connection string |
| `JWT_SECRET` | none, required | Signs the login tokens, at least 32 characters |
| `TRUSTED_PROXIES` | none | Proxies that may report the visitor's IP address |
| `TEST_DATABASE_URL` | none | Separate database for automated tests |
| `SEED_PASSWORD` | none | Password of the sample users, development only |

## Sample users

`go run ./cmd/seed` creates these accounts. They all use `SEED_PASSWORD`. It creates no
projects or tasks: enter your own in the application.

| Role | Acme Technologies | Globex Solutions |
|---|---|---|
| Organization Admin | `admin@acme.test` | `admin@globex.test` |
| Project Manager | `manager@acme.test` | `manager@globex.test` |
| Team Member | `priya@acme.test`, `arjun@acme.test` | `nikhil@globex.test` |

The Super Admin is `superadmin@projectsphere.test` and belongs to no organization.

## API

Run the API and open http://localhost:8080/swagger/index.html for the interactive
documentation. The same content is in [swagger.yaml](backend/apidocs/swagger.yaml).

## Tests

```
cd backend
go test ./...
```

Database tests use `TEST_DATABASE_URL` and are skipped when it is not set.

```
cd frontend
npm test -- --watch=false
```

## Documentation

- [docs/er-diagram.md](docs/er-diagram.md): database design
- [AGENTS.md](AGENTS.md): structure, conventions and security rules
- [docs/learning](docs/learning): an explanation of each part
