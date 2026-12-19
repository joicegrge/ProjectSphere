# Connect the local PostgreSQL

This computer has two versions: **PostgreSQL 18 on port 5432** and PostgreSQL 19 on
port 5433. The project uses version 18.

## 1. Open a query window

1. Open **pgAdmin 4** from the Start menu.
2. Expand **Servers** and open **PostgreSQL 18**. Enter the `postgres` password that
   was chosen during installation.
3. Expand **Databases**, right-click **postgres** and choose **Query Tool**.

## 2. Create the user and the databases

Choose your own password, using only letters and numbers. Run the statements
**one at a time**: select one, then press F5. PostgreSQL does not allow
`CREATE DATABASE` to run together with other statements.

```sql
CREATE ROLE projectsphere_app LOGIN PASSWORD 'your_password_here';
```

```sql
CREATE DATABASE projectsphere OWNER projectsphere_app;
```

```sql
CREATE DATABASE projectsphere_test OWNER projectsphere_app;
```

**Why a separate user?** `postgres` is the superuser and controls every database on
the computer. The app's user owns only these two databases, so a leaked password
does far less damage. This is called *least privilege*.

**Why a second database?** Automated tests create and delete data. They use
`projectsphere_test`, so they never touch the real data.

## 3. Tell the backend how to connect

In the `backend` folder, copy `.env.example` to `.env`. Then replace both `CHANGE_ME`
values in `.env` with your password:

```
DATABASE_URL=postgres://projectsphere_app:CHANGE_ME@localhost:5432/projectsphere?sslmode=disable
                        user              password  host      port database
```

Set `JWT_SECRET` too. The comment above it in the file shows how to create one.

`.env` is ignored by Git. Do not share it or paste the password into a chat.

## 4. Check it

Start the API with `go run ./cmd/api` in `backend`. It should print
`database connected`.

Then create the tables and load the sample users (no projects or tasks, you enter those
in the application):

```
go run ./cmd/migrate up
go run ./cmd/seed
```

| Message contains | Cause |
|---|---|
| `password authentication failed` | Wrong password in `.env`, or the role was not created |
| `database "projectsphere" does not exist` | The second statement was not run |
| `connection refused` | PostgreSQL is stopped, or the port is wrong |
