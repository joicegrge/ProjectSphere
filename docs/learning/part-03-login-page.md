# Part 3: Login page (frontend)

## What was built

The login page, the code that keeps a user signed in, and two simple first pages: one
for the Super Admin and one for organization members.

![Login page](../screenshots/login-desktop.jpg)

## What happens when you click "Sign in"

```
login.ts            checks the form
   |
auth.service.ts     POST /api/v1/auth/login
   |
api.interceptor.ts  adds the token (not yet here), turns errors into clear messages
   |
Go backend          checks the password, returns the token and the user
   |
session.service.ts  stores the token
   |
login.ts            opens /platform or /workspace, depending on the role
```

After that, the interceptor adds the token to every request by itself. No page has to
think about it.

## Ideas to know

**Reactive form.** The form is an object in TypeScript (`FormGroup`) with its rules
(`Validators`). The HTML only displays it. This makes the rules easy to test.

**Interceptor.** Code that every HTTP request passes through, like middleware in Go, but
in the browser.

**Guard.** Code that runs before a page opens and decides: open it, or go elsewhere.

**Signal and Observable.** A signal holds a value that the page shows, such as "is it
loading?". An Observable delivers a result later, such as the answer of a request.

**Standalone component.** A component that lists what it needs in `imports`, with no
extra module file.

**Design tokens.** All colours are in `_tokens.scss`. Change `--color-navy` there, and
every page changes.

## Files to open and read, in this order

1. `frontend/src/app/app.routes.ts`: the pages and who may open them
2. `frontend/src/app/features/login/login.ts` and `login.html`: the form
3. `frontend/src/app/core/services/session.service.ts`: where the token is kept
4. `frontend/src/app/core/interceptors/api.interceptor.ts`
5. `frontend/src/app/core/guards/auth.guards.ts`

## Questions you may be asked

**Can a user change their role in the browser and become an admin?** They could make the
admin page appear, but it would stay empty. The server reads the role from the database
on every request and answers 403. Guards are for convenience. Security is in Go.

**Where is the token stored, and is that safe?** In `sessionStorage`, or in
`localStorage` with "Remember me". Scripts on the page can read both, so an XSS attack
could steal it. Angular escapes all displayed text, which prevents the usual XSS. An
HttpOnly cookie would hide the token from scripts, but it needs protection against CSRF.
The assessment asks for an interceptor that sends the JWT, so we use a header.

**What happens when you refresh the page?** Signals are lost, but the token is still
stored. The guard calls `/auth/me` to load the user again before the page opens.

**Why is there no Microsoft login or registration link?** The requirements do not ask
for them. Accounts are created by administrators, and a button that does nothing would
be worse than no button.

## Try it yourself

1. Sign in as `priya@acme.test`, then open `/platform`. Which line sends you back?
2. Sign in, open the browser tools (F12), delete the token under Application, and
   refresh. Explain what happens.
3. Change `--color-navy` in `_tokens.scss`, look at the result, and change it back.
