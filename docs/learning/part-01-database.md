# Part 1: Database

## What was built

12 tables, the SQL migration that creates them, sample users for two organizations, and
tests that run on a real PostgreSQL. The picture is in [er-diagram.md](../er-diagram.md).

## How a table is made

```
ent/schema/task.go  --go generate-->  Go code to query tasks
        |
        '-- migrate diff -->  migrations/..._create_tables.sql  -- migrate up -->  PostgreSQL
```

1. You describe the table in Go, in `ent/schema`.
2. Ent generates type-safe code. A misspelled column is a compile error, not a
   failure in front of a user.
3. `migrate diff` compares your description with the existing migrations and writes the
   missing SQL to a new file.
4. `migrate up` runs the new files and remembers which ones are finished.

## Ideas to know

**ORM.** Ent lets us write `client.Task.Query()` and creates the SQL. It sends values
separately from the SQL text, which prevents SQL injection.

**Migration.** A numbered SQL file that changes the database. Like Git for tables:
everyone who runs the same files gets the same structure. An applied file is never
edited. A change always gets a new file.

**Foreign key.** A link that PostgreSQL checks. A task cannot point to a project that
does not exist.

**Index.** Like the index of a book: it finds rows without reading the whole table. Our
list indexes start with `tenant_id`, because those queries always filter by it.

**Transaction.** All or nothing. If creating an organization works but creating its
admin fails, `WithTx` undoes both.

**Mixin.** Columns that are written once and shared. `TenantMixin` adds a required
`tenant_id` that can never change.

## Tenant isolation, so far

Every table with organization data has a `tenant_id`. That alone does not isolate
anything: the column makes isolation possible, and the queries in Part 2 enforce it.
Say it this way if you are asked.

## Files to open and read, in this order

1. `backend/internal/domain/enums.go`: the allowed roles and statuses
2. `backend/ent/schema/common.go`: the shared columns
3. `backend/ent/schema/task.go`: a complete table
4. `backend/internal/database/ent.go`: the transaction helper
5. `backend/internal/database/database_test.go`: the rules, proven

Files directly inside `backend/ent` are generated. You do not need to read them.

## Questions you may be asked

**Why one shared database, and not one per organization?** It is simpler to run and to
update, and it suits many small tenants. The price is that every query must filter by
`tenant_id`, so we test that carefully.

**Why UUIDs and not 1, 2, 3?** Numbers can be guessed and show how many records exist.
UUIDs are extra protection only. The real protection is the tenant check.

**Why check rules in the database when Go also validates?** Go gives friendly messages.
The database is the last line of defence if the code has a bug, or if someone edits
the data directly.

**Why is the email unique on the whole platform?** Everyone uses one login page and
must not choose a tenant, so the email alone has to identify the user. The downside is
that one person needs two emails to work for two organizations.

**Why store a hash and not the password?** A hash cannot be turned back into the
password. bcrypt is slow on purpose and adds a random salt, so a stolen table is very
hard to use.

**Why are files not stored in the database?** Large files make the database and its
backups slow. We store the file on disk and its details in `attachments`.

## Try it yourself

1. Once you have created a few projects and tasks in the application (from Part 7), run
   the query below in pgAdmin on `projectsphere`, and explain each join. Until then it
   returns no rows.
   ```sql
   SELECT t.name AS organization, p.name AS project, k.title, k.status, u.full_name
   FROM tasks k
   JOIN projects p ON p.id = k.project_id
   JOIN tenants t ON t.id = k.tenant_id
   LEFT JOIN users u ON u.id = k.assignee_id
   ORDER BY t.name, p.name;
   ```
   Why is the last one a `LEFT JOIN`? Because a task may have nobody assigned, and a
   normal join would hide it.
2. Try to break a rule, and read the error:
   ```sql
   UPDATE tasks SET status = 'finished';
   ```
