---
name: add-backend-module
description: Steps for adding a backend module or endpoint (projects, tasks, users and so on) to the Go API. Use when creating or extending an API resource.
---

# Add a backend module

Work from the database outwards. Follow the rules in AGENTS.md.

1. **Schema** (`ent/schema`): fields, relationships, unique constraints and indexes.
   Tenant-owned tables have a required tenant ID, with an index that starts with it.
2. **Migration**: generate the Ent code and a new versioned migration. Never edit
   a migration that was already committed.
3. **Repository**: the Ent queries. Every method on tenant data takes the tenant ID
   as a parameter and filters by it, including update and delete.
4. **Service**: business rules and permission checks. Confirm that every ID sent by
   the client (assignee, project, member) belongs to the same tenant.
5. **DTO**: request structs with `binding` validation, and separate response structs.
   Do not accept a tenant ID and do not return private fields.
6. **Handler**: bind, call the service, respond. Use `c.Error(err)` for failures.
7. **Route** (`server/router.go`): add authentication and the allowed roles.
8. **List endpoints**: pagination with a maximum page size, and an allow-list of
   sortable columns.
9. **Audit log** for important changes, plus the Swagger comments.
10. **Tests**: success, invalid input, wrong role and another tenant's record.

Finish with `gofmt -l .`, `go vet ./...` and `go test ./...`.
