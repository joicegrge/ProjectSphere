# Docker: step-by-step guide

You create these files yourself. Read the short explanation above each one, so you can explain it later.

**Words to know:** an *image* is a packaged program with everything it needs. A *container* is a
running image. *Compose* starts several containers together from one file. A *volume* is storage that
survives when a container is deleted.

You will create these files:

```
backend/Dockerfile
backend/.dockerignore
frontend/Dockerfile
frontend/.dockerignore
frontend/nginx.conf
docker-compose.yml        (in the project folder)
.env                      (in the project folder, never committed)
```

## 1. backend/Dockerfile

Two stages: the first has the Go compiler and builds the programs. The second is small and only holds
the results, so the final image has no source code and no compiler. It runs as a normal user.

```dockerfile
FROM golang:1.27-alpine AS build
WORKDIR /src
# Dependencies first: Docker reuses this step until go.mod changes.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/ ./cmd/api ./cmd/migrate ./cmd/seed

FROM alpine:3
RUN adduser -D -u 10001 app && mkdir -p /data/uploads && chown -R app /data
COPY --from=build /out/ /usr/local/bin/
USER app
EXPOSE 8080
CMD ["api"]
```

## 2. backend/.dockerignore

Keeps your secrets and uploads out of the image.

```
.env
.env.*
uploads
bin
*.exe
```

## 3. frontend/nginx.conf

Nginx serves the built Angular files and passes `/api` on to the backend, so the browser talks to one
address only.

```nginx
server {
    listen 80;
    root /usr/share/nginx/html;
    index index.html;

    # A little above the largest upload limit the platform allows (50 MB).
    client_max_body_size 51m;

    add_header X-Content-Type-Options nosniff always;
    add_header X-Frame-Options DENY always;
    add_header Referrer-Policy no-referrer always;

    location /api/ {
        proxy_pass http://api:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # Angular handles its own addresses: unknown paths get index.html.
    location / {
        try_files $uri $uri/ /index.html;
    }
}
```

## 4. frontend/Dockerfile

```dockerfile
FROM node:24-alpine AS build
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM nginx:alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/dist/frontend/browser /usr/share/nginx/html
EXPOSE 80
```

## 5. frontend/.dockerignore

```
node_modules
dist
.angular
test-results
playwright-report
```

## 6. docker-compose.yml (project folder)

The order matters: the database must be ready, then the migrations run once, then the API starts, then
the website. `${NAME}` is read from the `.env` file, so no password is written here.

```yaml
services:
  db:
    image: postgres:18-alpine
    environment:
      POSTGRES_USER: projectsphere
      POSTGRES_PASSWORD: ${DB_PASSWORD:?set DB_PASSWORD in .env}
      POSTGRES_DB: projectsphere
    volumes:
      - db-data:/var/lib/postgresql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U projectsphere -d projectsphere"]
      interval: 5s
      retries: 20

  migrate:
    build: ./backend
    command: ["migrate", "up"]
    environment: &api-env
      APP_ENV: production
      DATABASE_URL: postgres://projectsphere:${DB_PASSWORD}@db:5432/projectsphere?sslmode=disable
      JWT_SECRET: ${JWT_SECRET:?set JWT_SECRET in .env}
      UPLOAD_DIR: /data/uploads
    depends_on:
      db:
        condition: service_healthy

  api:
    build: ./backend
    environment: *api-env
    volumes:
      - uploads:/data/uploads
    depends_on:
      migrate:
        condition: service_completed_successfully

  web:
    build: ./frontend
    ports:
      - "8081:80"
    depends_on:
      - api

  # Only when you ask for it: loads the sample users.
  seed:
    build: ./backend
    command: ["seed"]
    profiles: ["sample"]
    environment:
      <<: *api-env
      APP_ENV: development
      SEED_PASSWORD: ${SEED_PASSWORD:-}
    depends_on:
      migrate:
        condition: service_completed_successfully

volumes:
  db-data:
  uploads:
```

## 7. .env (project folder)

```
DB_PASSWORD=choose-a-password-with-letters-and-numbers-only
JWT_SECRET=paste-a-long-random-text-of-40-or-more-characters
SEED_PASSWORD=choose-the-password-for-the-sample-users
```

Use only letters and numbers in `DB_PASSWORD`, because it is part of a web address.
To make a random secret in PowerShell:

```powershell
-join ((48..57) + (65..90) + (97..122) | Get-Random -Count 48 | ForEach-Object {[char]$_})
```

`.env` is already in `.gitignore`.

## Run it

Start Docker Desktop and wait until it says it is running. Then, in the project folder:

```powershell
docker compose up --build -d
```

```powershell
docker compose --profile sample run --rm seed
```

Open http://localhost:8081 and sign in as `admin@acme.test` with your `SEED_PASSWORD`.

This is a new, separate database inside Docker. It does not contain the data on your own PostgreSQL.

## Check and stop

| Command | What it does |
|---|---|
| `docker compose ps` | which containers run |
| `docker compose logs api` | the API's messages |
| `docker compose down` | stop; your data stays |
| `docker compose down -v` | stop and **delete** the database and uploads |

## If something fails

| Message | Meaning |
|---|---|
| `set DB_PASSWORD in .env` | the `.env` file is missing or not in the project folder |
| `port is already allocated` | change `8081:80` to another number, such as `8082:80` |
| `migrate` exited with 1 | run `docker compose logs migrate`; if you changed `DB_PASSWORD` after the first start, run `down -v` |
| `cannot connect to the Docker daemon` | Docker Desktop is not running |

These files were written from the project's settings and have not been run yet. If a step fails, keep
the error message.

## Questions you may be asked

**Why two stages?** A smaller and safer image: no compiler and no source code in what runs.

**Why is migrate its own service?** The database is changed once, before the API starts, not by every copy of the API.

**Where are secrets?** In `.env` on the machine, never in an image or in Git.

**What would you add for real production?** HTTPS, `sslmode=verify-full` for a remote database, backups, and
`TRUSTED_PROXIES` so the audit log records the visitor's address and not the address of Nginx.
