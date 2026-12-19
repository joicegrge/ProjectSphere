# Part 0: Setup

## What was built

Three programs that talk to each other:

```
Browser (Angular)  --HTTP/JSON-->  Go API (Gin)  --SQL-->  PostgreSQL
localhost:4200                     localhost:8080          localhost:5432
```

- **Angular** draws the screens. It never touches the database.
- **Go** makes every decision: who you are, and what you may see or change.
- **PostgreSQL** stores the data permanently.

Anyone can change what runs in their own browser, so security must live in Go.

## Follow one request

You open `/status`. This is what happens:

1. `app.routes.ts` matches the address and downloads only that page's code
   (**lazy loading**).
2. `system-status.ts` asks `health.service.ts` for the status.
3. The service sends `GET /api/v1/health/ready`. During development,
   `proxy.conf.json` forwards every `/api` request from port 4200 to port 8080.
4. In Go, the request passes through the **middleware** in `router.go`:
   request ID, logger, recovery, error handler.
5. `handlers/health.go` pings PostgreSQL.
6. The answer returns as JSON. The page stores the result in a **signal**, and
   Angular updates the screen.

Every later feature, including login, projects and tasks, follows this same path.

## Ideas to know

**Middleware** is code that runs around every request. It lets us write logging or
authentication once, not in every endpoint.

**Layers** give each piece one job. Handlers deal with HTTP, services hold business
rules, and repositories talk to the database. Each can be tested and changed alone.

**Central error handling** means handlers only report an error. One middleware
decides what the user sees. Unexpected errors are logged in full, but the user gets a
generic message, so internal details never leak.

**Environment configuration** keeps passwords in `.env`, outside the code and Git.

**Dependency injection** means a component receives what it needs. The health handler
accepts anything with a `PingContext` method, so tests give it a fake database.

## Files to open and read, in this order

1. `backend/cmd/api/main.go`: how the server starts and stops
2. `backend/internal/server/router.go`: the list of URLs and middleware
3. `backend/internal/handlers/health.go`: a complete handler
4. `backend/internal/middleware/errors.go`: how errors become responses
5. `frontend/src/app/features/system-status/system-status.ts`: a complete component

## Questions you may be asked

**Why are there two health endpoints?** The first says the process is alive. The
second says it can do real work, because it also checks the database. If the database
is down, restarting the API would not help, so the two must be told apart.

**What happens if a handler crashes?** The recovery middleware catches the panic, logs
it and returns a 500. Other users are not affected.

**What is graceful shutdown?** On Ctrl+C the server stops accepting new requests, but
gives running ones up to 10 seconds to finish.

**What is a connection pool?** Opening a database connection is slow, so a set of open
connections is kept and reused. Ours allows at most 25.

**Why does the proxy exist?** Browsers block calls to a different origin unless the
server allows them (CORS). With the proxy, the browser sees only one origin.

## Try it yourself

1. Stop PostgreSQL in Windows Services, click **Check again**, and explain the message.
   Then start it again.
2. Add `GET /api/v1/ping` that returns `{"status":"pong"}`. You need one handler method
   and one route. Remove it when you are done.
