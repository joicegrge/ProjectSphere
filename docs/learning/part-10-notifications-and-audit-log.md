# Part 10: Notifications and the audit log

## What was built

| Page | Who | What it does |
|---|---|---|
| Notifications | everybody in an organization | your own alerts, newest first; opening one marks it as read and goes to the task or project |
| Menu number | everybody in an organization | the unread count next to "Notifications", refreshed on every page change and every minute |
| Audit log | people with the permission `audit.view` | the history of the organization, filtered by kind of activity |

## When is an alert sent?

| Event | Who is told |
|---|---|
| A task is created for somebody, or given to a new assignee | the assignee |
| The status of a task changes | the creator of the task and its assignee |
| A comment is written | the assignee and the creator of the task |
| A person is added to a project | that person |

Three rules apply to every alert (`notify` in `services/notifications.go`):

1. **Never tell people about their own action.** The person who did it is skipped.
2. **One alert per person.** If somebody is both creator and assignee they get one.
3. **Same transaction as the action.** If the action fails and is rolled back, no alert exists.
   An alert about something that did not happen would be a bug.

Saving a task again with the same assignee sends nothing (`sameUser`).

## Security rules

- Every notification query filters by the **organization and the user** from the login. There is no
  parameter that names another person. Somebody else's alert answers 404, like one that does not exist.
- The audit log is filtered by the organization of the login, so it never contains the entries of
  another organization or of the platform.
- The filter "category" is a fixed list (`auditCategories`) that maps to a start of the action name. The
  request never carries free text that becomes part of a query.
- The permission `audit.view` is checked on every request, from the database.
- The audit log has no update and no delete in code: it is only added to.
- The Super Admin has no access to either, as for all business records (Part 5 rule).

## Ideas to know

**Polling.** The menu asks for the unread count every minute and after each page change. It is the
simplest way that works everywhere. Real-time alternatives are WebSockets or server-sent events; they
are better when many alerts come quickly, but need more to run and test. A good answer in the interview:
"I chose polling because it is simple and robust; I would move to SSE if the product needs instant alerts."

**An alert is not a foreign key to the task.** `entity_id` is only a number. When the task is deleted the
alert stays, and opening it shows "This task does not exist."

**The shared number.** `NotificationService.unread` is a signal in one service. The menu and the
page both read it, so marking all as read changes the menu at once without another request.

## Files to open and read, in this order

1. `backend/internal/services/notifications.go`: `notify` and the reading rules
2. `backend/internal/services/tasks.go`: where the alerts are sent
3. `backend/internal/services/audit.go` and `repositories/audit.go`
4. `backend/internal/server/notifications_test.go`
5. `frontend/src/app/layout/shell/shell.ts` (polling) and `features/notifications/`

## Questions you may be asked

**Why send the alert inside the transaction?** So that the action and its alert succeed or fail together.

**How do you stop one user from reading another's notifications?** Every query filters by tenant and by
the user ID of the login. There is no way to name another user.

**How would you add e-mail alerts?** Keep `notify` as the one place that creates alerts and add a second
step that sends e-mail after the commit, so a mail problem can never roll back the action.

**Why can the audit log not be edited?** An audit log is evidence. The repository has only "record"
and "list".

## Try it yourself

1. As the manager, give a task to Priya. Sign in as Priya: see the number in the menu. Open the alert.
2. As Priya, change the status. As the manager: what do you see?
3. As the Organization Admin, open the Audit log and filter "Tasks". As Priya, try the address
   `/workspace/audit-log`. What happens?
