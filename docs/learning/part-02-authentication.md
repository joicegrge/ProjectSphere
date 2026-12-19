# Part 2: Login and security (backend)

## What was built

| Endpoint | Who | Purpose |
|---|---|---|
| `POST /api/v1/auth/login` | everyone | check email and password, return a token |
| `POST /api/v1/auth/logout` | logged in | end all sessions of the user |
| `GET /api/v1/auth/me` | logged in | the user's own profile |
| `GET /api/v1/platform/tenants/totals` | Super Admin | number of organizations |
| `GET /api/v1/organization` | organization members | the user's own organization |

Try them at http://localhost:8080/swagger/index.html while the API is running.

## How login works

1. The limiter checks that there were not too many attempts.
2. The user is found by email.
3. bcrypt compares the password with the stored hash.
4. The user and their organization must be active.
5. The server creates a **JWT** and returns it with the profile.

## How every later request is checked

```
Request + token
   |
Authenticate    Who are you?      wrong or old token -> 401
   |
RequireRole     May you do this?  wrong role         -> 403
RequireTenant   Are you a member? Super Admin        -> 403
   |
Handler -> Service -> Repository (filters by tenant ID)
```

**This is how tenant isolation works.** The token contains only the user's ID. On every
request, the server reads the user from the database and takes the tenant from there.
Nothing the user types, such as a URL, header or body, can change it. The test
`TestTenantCannotBeChosen` tries all of these and fails to get in.

## Ideas to know

**JWT.** A pass with a signature. Anyone can read it, but changing one letter breaks the
signature, and only the server has the secret to make a new one.

**Authentication and authorization.** Authentication is who you are (401 if unknown).
Authorization is what you may do (403 if not allowed).

**RBAC.** Role-Based Access Control: rights belong to roles, and users have a role.

**Why logout works.** A JWT alone cannot be cancelled. So each token carries the user's
`token_version`. Logout raises the number in the database, and all older tokens stop
matching.

## Files to open and read, in this order

1. `backend/internal/server/router.go`: which areas are public, platform or tenant
2. `backend/internal/middleware/auth.go`: the three checks
3. `backend/internal/services/auth.go`: the login rules
4. `backend/internal/security/token.go`: creating and checking tokens
5. `backend/internal/server/auth_test.go`: the attacks

## Questions you may be asked

**Why not put the role and tenant in the token?** They would stay old until the token
expires. Reading them each time costs one small query, but a deactivated user is locked
out at once.

**Why the same message for a wrong email and a wrong password?** Otherwise an attacker
could find out which emails have an account. The server also does the same amount of
password checking in both cases, so the response time does not give it away.

**How do you stop password guessing?** Five attempts per account and address in 15
minutes, and 50 per address. The counters are in memory, so they restart with the
server. With several servers they would move to Redis.

**Why does logout sign out every device?** It is the simple and safe choice with one
version number per user. Signing out a single device would need a table of sessions.

**What if someone steals a token?** It works until it expires or the user logs out. That
is why it lasts 8 hours, or 7 days with "Remember me", and why production needs HTTPS.

## Try it yourself

1. Copy a token from Swagger into https://jwt.io and look inside. Use only a sample
   account for this. Which information is missing on purpose, and why?
2. Write a failing test first: a Project Manager must not reach
   `/platform/tenants/totals`. Then find the line in `router.go` that makes it pass.
