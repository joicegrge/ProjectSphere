# Part 8: Tasks and My Tasks

## What was built

| Page | Who | What it does |
|---|---|---|
| Tasks | everybody in an organization | every task of the projects you can see, with search, filters, sorting and pages |
| My tasks | everybody in an organization | only the tasks assigned to you |
| Task page | the people who may see the task | details, status, edit and delete |
| Tasks card on a project page | the people who may see the project | the tasks of that project, with "New task" |

![My tasks on a phone](../screenshots/my-tasks-mobile.jpg)
![A task on a phone](../screenshots/task-detail-mobile.jpg)

## The rules

**Who sees a task?** Everybody who can see its project (Part 7). The query joins the task to the
project scope, so a task of an invisible project is never loaded. It answers 404.

**Who may do what?**

| Action | Rule |
|---|---|
| Create a task | permission `task.create`, in a project you can see |
| Edit a task | permission `task.update` |
| Delete a task | permission `task.delete` |
| **Change the status** | **the person it is assigned to, always**, or anybody with `task.update` |

The last row is the important one. A Team Member has no permission to edit tasks by default, but
the work on their own tasks is theirs, so they can always move it from "To do" to "Done". They
cannot touch the tasks of other people.

**Who can get a task?** Only the manager or a member of the project, and only if active. This is
checked in `assigneeProblem`. Every reason gives the same message, so it reveals nothing about people
of other organizations.

**A task never changes its project.** The edit request has no project field. Moving a task would mean
checking rights in two projects, and it is not needed.

**Leaving a project frees the tasks.** When a member is removed, or a manager is replaced, their tasks
in that project become unassigned in the same transaction. Nobody keeps work in a project they have
no access to.

## "My tasks" and security

`GET /tasks?mine=true` asks for the tasks of the user who sends the request. The server fills in the
user's own ID. The request cannot name another person: if `assigneeId` is also sent, `mine` wins. A
test sends both.

## Ideas to know

**Done means a completion time.** `completed_at` is set when the status becomes done, kept while it
stays done, and cleared when the task is reopened. The database has a check rule that enforces the
pair, so even a bug cannot save "done without a time".

**Overdue is decided by the server.** `overdue` is true when the due date is before today and the task
is not done. The page only shows it. Doing it in one place means the list, the filter and, later, the
dashboard always agree.

**Empty dates go last.** Sorting by due date normally puts tasks without a date first when descending.
`NULLS LAST` keeps them at the end in both directions.

**Sorting by importance.** Priority and status sort by their position in a list, the same method as
for projects.

**One list for three pages.** `TaskList` serves Tasks, My tasks and the project page. A small
`autoLoad: false` option of `listLoader` lets it wait for its inputs, which are not known while the
component is created.

## Files to open and read, in this order

1. `backend/internal/services/tasks.go`: the rules above
2. `backend/internal/repositories/tasks.go`: visibility in the query, `NULLS LAST`
3. `backend/internal/server/tasks_test.go`: the attacks
4. `frontend/src/app/features/tasks/task-list.ts`
5. `frontend/src/app/features/tasks/task-form-dialog.ts`

## Questions you may be asked

**Why may an assignee change the status without a permission?** It is their own work. Making them ask
an administrator to switch on a permission for every Team Member would make the tool unusable.

**How do you stop a Team Member from setting a task to done for somebody else?** `ChangeStatus` checks
that the task is assigned to the caller, or that the caller has `task.update`. Otherwise 403.

**What happens to a task when its assignee is removed from the project?** It becomes unassigned. The
task stays, so the work is not lost.

**Why does the list say whether a task is overdue, instead of the page working it out?** The page would
need the current date, and the browser clock can be wrong. One definition on the server is also used by
the filter.

## Two small bugs on the way

- The empty list on a project page said "Try a different search or filter" before anybody searched,
  because the fixed project was counted as a filter. The condition now ignores the project when it
  is fixed by the page.
- A test user without a `permissions` list crashed the task list. Real users always have one, so only
  the test data was wrong.

## Try it yourself

1. As `manager@acme.test`, create a project, add `priya@acme.test`, and create two tasks: one for Priya
   with yesterday as the due date, one for nobody. Sign in as Priya. Which of the two can she change?
2. As the administrator, remove "Delete tasks" from Project Managers. As the manager, refresh a task
   page. Which button disappeared?
3. In `tasks.go`, remove the check `existing.AssigneeID == nil || *existing.AssigneeID != actor.UserID`.
   Which test fails?
