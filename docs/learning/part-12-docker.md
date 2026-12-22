# Part 12: Running the application with Docker

Setup steps are in [../docker-guide.md](../docker-guide.md). This page explains what they do.

## Words to know

| Word | Meaning |
|---|---|
| Image | a packaged program with everything it needs |
| Container | a running image |
| Compose | one file that starts several containers together |
| Volume | storage that survives when a container is deleted |
| Network | a private connection between containers; they find each other by service name |

## What `docker compose up --build -d` does

| Line on screen | What happened |
|---|---|
| `Image postgres:18-alpine Pulled` | PostgreSQL was downloaded |
| `Network projectsphere_default Created` | the containers can talk to each other |
| `Volume projectsphere_db-data Created` | permanent storage for the database |
| `Volume projectsphere_uploads Created` | permanent storage for uploaded files |
| `db-1 Healthy` | the database is ready for connections |
| `migrate-1 Exited` | the tables were created and the job stopped. This is correct |
| `api-1 Started` | the Go backend is running |
| `web-1 Started` | Nginx is serving the Angular app |

`--build` makes our own images first. `-d` runs them in the background.

## How a request travels

```
Browser -> localhost:8081 -> web (Nginx)
                              |-- pages: the built Angular files
                              `-- /api/... -> api (Go) -> db (PostgreSQL)
```

Only `web` is reachable from the computer. The API and the database stay on the private network.

## Ideas to know

- **Two stages in each Dockerfile:** the first builds, the second only holds the result. The image is
  smaller and safer, with no compiler and no source code.
- **Order matters:** database healthy, then migrations once, then API, then website.
- **Secrets:** the `.env` file of the project folder, never in an image or in Git.
- **Two databases:** the one in Docker is separate from the PostgreSQL installed on the computer.
- `docker compose down` keeps the data. `docker compose down -v` deletes it.

## Problems that happened, and how they were solved

| Symptom | Cause | Fix |
|---|---|---|
| `failed to connect to the docker API` | Docker Desktop was not running | start it and wait |
| `i/o error`, `read-only file system` | the C: drive was full | free space, move Docker's disk image to another drive |
| the disk move failed, "used by another process" | something still held Docker's disk file | restart the computer, then move again |
| `unexpected NUL in input` in Go's own files | the Go image was damaged while the disk was full, and reused from the cache | `docker builder prune -af`, remove the images, `docker compose build --pull --no-cache` |

This is a good story for the interview: read the first real error, find whether it is your code or your
environment, and fix the cause.

## Questions you may be asked

**Why is migrate a separate service?** The database is changed once, before the API starts.

**Why does the browser not call the API directly?** Nginx gives one address for both, so no
cross-origin settings are needed and the API is not exposed.

**What is missing for real production?** HTTPS, backups, `sslmode=verify-full` for a remote database, and
`TRUSTED_PROXIES` so the audit log records the visitor's address.
