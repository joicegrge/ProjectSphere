# Part 12: Testing

## Three levels of tests

| Level | What it checks | Where | Run it |
|---|---|---|---|
| Backend | rules, permissions, tenant isolation, on a real PostgreSQL | `backend/internal/**/*_test.go` | `go test ./...` in `backend` |
| Frontend | components and forms, with the server replaced by a fake | `frontend/src/**/*.spec.ts` | `npm test -- --watch=false` in `frontend` |
| End to end | the whole app in a real browser | `frontend/e2e/workflow.spec.ts` | `npm run e2e` in `frontend` |

There are many small tests and only one end-to-end test on purpose. Small tests are fast and say
exactly what broke. The end-to-end test is slower, but proves the pieces work together.

## The end-to-end story

1. A Project Manager creates a project, adds a Team Member and gives them a task.
2. The Team Member sees the alert, opens the task, comments, uploads and downloads a file, and marks it done.
3. The manager signs in again and sees the progress and the alert.

## How it stays away from your data

`npm run e2e` starts `backend/cmd/e2e`, which empties a schema called `e2e` in the **test** database, applies
the migrations and loads the sample users. It serves on port 8090 and the app on 4300, so your own
servers can keep running. The sample password is new on every run.

It uses the Edge browser of Windows. After a run, `npx playwright show-report` shows the steps.
A failed run keeps a screenshot and a trace.

## Questions you may be asked

**Why a real database in the backend tests?** Tenant isolation lives in the queries. A fake database
cannot show that a query forgot the organization.

**How do tests not disturb each other?** Each backend test gets its own temporary schema.

**What is not tested?** One browser only, one happy story end to end, no load tests. Say this honestly.

## Try it yourself

1. Run `npm run e2e`, then `npx playwright show-report`.
2. In a task repository query, remove the tenant filter. Which backend test fails? Put it back.
