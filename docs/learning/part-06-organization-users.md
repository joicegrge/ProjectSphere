# Part 6: Organization and users

## What was built

| Page | Who | What it does |
|---|---|---|
| Users | Organization Admin | list with search, filters, sorting and pages; add, edit, activate, deactivate, reset password |
| Roles & permissions | Organization Admin | choose what Project Managers and Team Members may do |
| Organization | Organization Admin | edit the company profile (the code is fixed) |
| My profile | everyone | edit your own details, change your own password |

![Users on a phone](../screenshots/users-mobile.jpg)

## Who may do what

```
Organization Admin   everything in this part, for their own organization only
Project Manager      read the organization, edit their own profile
Team Member          read the organization, edit their own profile
Super Admin          edit their own profile. No access to any organization's users.
```

The routes sit in the `orgAdmin` group of `router.go`. A second layer, `RequireRole`, makes
the backend refuse everybody else with 403. The menu and the route guard in Angular only
keep the screens tidy.

## Rules that protect the organization

1. **The organization comes from the login, never from the request.** `POST /users` has no
   tenant field. The test `TestCreateUser` sends `tenantId` of another organization in the
   body, and the user is still created in the administrator's own one.
2. **A user of another organization does not exist.** `FindInTenant` and every update filter
   by tenant ID. Using the real ID of a Globex user as an Acme administrator gives 404, the same
   answer as for an ID that does not exist.
3. **An administrator cannot lock the organization out.** You cannot lower your own role,
   deactivate yourself, or reset your own password through the admin screens. Because the
   person acting is always an active administrator, at least one always remains.
4. **Deactivating really ends the session.** The same update that sets `inactive` also raises
   `token_version`, so the old token stops working at once.
5. **Passwords never appear anywhere.** The history says "password reset", not the password,
   and the response never contains the hash. A test checks both.

## Ideas to know

**Temporary password.** The administrator sets a password and tells the person in person.
That is why the login page says "ask your administrator to reset it". The person then changes
it on their profile page.

**Changing your own password.** The server checks the current password first. Five wrong
tries in 15 minutes block further tries, so a stolen token cannot be used to guess it. On
success every session ends, including the current one, and the browser returns to the login
page with a message.

**Permissions are rows.** `role_permissions` has one row per allowed action. "Save" replaces
all rows of a role in one transaction, so a role is never half changed. The history records what
was added and removed.

**Permissions and the menu.** A user's permissions arrive when they sign in, so a change shows
in their menu at the next sign-in. The backend checks the database on every request, so a
removed permission stops working at once.

**`dive` in validation.** `binding:"dive,permission"` checks each item of the list, so an unknown
permission such as `project.destroy_everything` gives 422.

## Files to open and read, in this order

1. `backend/internal/services/users.go`: the rules above
2. `backend/internal/repositories/user_admin.go`: every query filters by tenant
3. `backend/internal/services/account.go`: your own password
4. `backend/internal/server/users_test.go`: the attacks
5. `frontend/src/app/features/users/user-form-dialog.ts`: one form for add and edit
6. `frontend/src/app/features/permissions/permissions.ts`

## Questions you may be asked

**How do you stop an administrator from removing all administrators?** They cannot change their
own role or status, so the person acting always stays an active administrator.

**How does a deactivated user lose access while their token is still valid?** The update raises
`token_version`, and every request compares it with the version in the token.

**Why return 404 and not 403 for a user of another organization?** A 403 would confirm that the
user exists. 404 tells the attacker nothing.

**Why is the email unique on the whole platform and not per organization?** The login page has no
organization field, so the email alone has to identify the user.

**Why can an administrator not see a password, only reset it?** Passwords are stored as one-way
hashes, so nobody, including us, can read them.

## A bug the browser found

The Users page crashed when it opened. The cause: `inject(SessionService)` was written inside
a `computed(() => …)`. That code runs later, when the page is drawn, and Angular allows `inject()`
only while a component is being created. The build and the existing tests passed, because no test
opened the page. The fix is to inject the service as a normal field and use it inside the computed
value. The new `users.spec.ts` renders the page with a logged-in user, so this cannot come back.

## Try it yourself

1. Sign in as `admin@acme.test`. Add a Team Member, sign out, and sign in as them with the
   temporary password. Which menu entries are missing, and why?
2. As the administrator, give Team Members "View the audit log" in Roles & permissions. Sign in as a
   Team Member again. What changed in the menu?
3. In `users.go`, remove the check `id == actor.UserID` from `SetStatus`. Which test fails?
