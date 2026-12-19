# Part 5: Super Admin area

## What was built

| Page | Who | What it does |
|---|---|---|
| Dashboard | Super Admin | number of organizations (from Part 4) |
| Organizations | Super Admin | list with search, filter, sorting and pages; register; activate or deactivate |
| Activity | Super Admin | history of the platform, with a category filter |
| Settings | Super Admin | support email, upload limit and sign-in length |
| Support access | Super Admin | own requests, and a read-only view of an approved organization |
| Support access | Organization Admin | approve, reject or end the requests for their organization |

![Organizations](../screenshots/organizations.jpg)

## The rule behind the whole part

The assessment says a Super Admin "does not automatically get unrestricted access to
tenant business records; support access must be explicitly authorized." We built that as
a small process with five states:

```
            Super Admin asks              Org Admin decides
 (nothing) ------------------> pending --------------------> approved ---> expired
                                  |   \                        |   \       (time is over)
                  Super Admin     |    '--> rejected           |    '--> revoked
                  withdraws ------'                            |         (either side ends it)
                                                               '--> Super Admin may read
```

Three details make it safe, and you should be able to explain each one:

1. **The tenant comes from the approval, not from the URL.** The Super Admin opens
   `/support-access/{request id}/workspace`. The server looks up that request, checks
   that it belongs to the logged-in Super Admin, and reads the organization from the
   request itself. There is no organization ID that could be changed.
2. **Expiry needs no background job.** Every request compares `expires_at` with the
   current time. A request that ran out simply counts as "expired".
3. **Every look is recorded first.** `View` writes `support.viewed` into the history of
   the organization, and only then returns data. If writing fails, nothing is shown.

What support can see is small on purpose: counts, and the names, status and priority of
the newest 20 projects. Tasks, comments and files are not included.

## Ideas to know

**Registration is a transaction.** `Register` creates the organization, its standard
permissions and its first administrator, and writes the history. If one step fails,
nothing is saved. An organization without an administrator would be useless.

**Sorting uses an allow-list.** The URL says `sort=name`. The repository has a map from
the allowed names to real columns, and anything else falls back to the default. A value
like `name;DROP TABLE` never reaches SQL. The request is also refused by validation.

**Two layers of checking.** The backend validator answers with `422` and a message for
each field. The Angular form checks the same rules to give an answer without waiting.
Both exist, because the backend must never trust the browser.

**Two people cannot spoil each other's work.** `Approve` changes the row only `WHERE
status = 'pending'`. If somebody else was faster, zero rows change and the user sees "This
request was already changed". Without this, a rejected request could be approved.

**The Super Admin sees activity, not people.** `toActivityResponse` shows "Organization
member" instead of a name. The platform can see that something happened in an
organization, without learning who did it. Work such as `project.created` is not part of
the platform's history at all.

**`listLoader` (frontend).** One small function that every list uses. It keeps the page,
the loading state and the error in signals. Its `switchMap` throws away the answer of an
older request, so a slow answer can never replace a newer one while somebody is typing.

## Files to open and read, in this order

1. `backend/internal/services/support.go`: the whole approval process
2. `backend/internal/services/tenants.go`: registration and deactivation
3. `backend/internal/server/router.go`: which route sits in which area
4. `backend/internal/server/platform_test.go`: the attacks and what they prove
5. `frontend/src/app/core/list-loader.ts`
6. `frontend/src/app/features/organizations/organizations.ts`

## Questions you may be asked

**Can the Super Admin read a tenant's data directly?** No. The routes for tenant data
are behind `RequireTenant`, which refuses a user without an organization. The only way
in is the support view, which needs an approval, expires, and is recorded.

**What happens to a deactivated organization's users who are logged in?** Every request
loads the user and their organization from the database and checks both statuses, so the
next request returns 401. Nothing has to be cleaned up.

**Why deactivate instead of delete?** The history, projects and files must stay
complete. Deleting an organization could not be undone, and the Super Admin should not
be able to destroy a customer's data with one click.

**Why is `409` used for "code already taken"?** It means the request is valid, but
conflicts with the current data. `422` means the request itself is wrong, such as an
invalid email.

**Why does the setting for the sign-in length matter?** It shows that a setting really
changes behaviour: `AuthService.Login` reads it on every login. The test changes it to 1
hour and checks the expiry of the next token.

**What happens if two administrators are registered with the same code at the same
moment?** Both pass the check, but the unique rule of the database stops the second one.
The service turns that into a normal `409` message and undoes its transaction.

## A bug worth remembering

While testing the "Request support access" dialog in the browser, clicking Send reloaded
the whole page. The cause: the `<form>` had no form directive (`[formGroup]`), so
Angular never handled the submit and the browser submitted the page the old way. Unit
tests of the logic did not find it, because they never clicked the button. Now a test
submits the form and checks that the request is sent. Moral: test what the user does,
not only what the code does.

## Try it yourself

1. Register an organization, sign in as its new administrator, and open Support access.
   Why is the list empty?
2. As Super Admin, request access to it. Sign in as the administrator, approve for 1
   hour, and open the view as Super Admin. Where did that show up in the Activity page?
3. In `support.go`, remove the line that records `support.viewed`. Which test fails?
