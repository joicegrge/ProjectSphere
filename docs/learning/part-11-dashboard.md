# Part 11: The organization dashboard

## What was built

The start page of every organization member, from one request: `GET /api/v1/dashboard`.

| Block | What it shows |
|---|---|
| Four numbers | projects, open tasks, **my** open tasks, overdue tasks |
| Tasks by status | one bar per status, as a share of all visible tasks |
| Active projects | up to 5, the ones ending first, with "x of y tasks done" |
| Overdue tasks | up to 5, the oldest due date first, with a link to the rest |
| Recent activity | the last 5 entries of the audit log, **only for people with `audit.view`** |

## The important rule: the numbers follow what you may see

A Team Member must not learn how many tasks exist in projects they are not part of, not even as a
number. So the dashboard does not have its own rules. It reuses the **same scope** as the lists:

- the Organization Admin counts the whole organization;
- everybody else counts only the projects they manage or belong to.

`DashboardService` calls `ProjectService.List` and `TaskService.List` for the two lists, and two new
grouped queries (`StatusCounts`) for the numbers. Both use `ProjectScope`. One rule in one place means
the dashboard can never disagree with the lists.

## Ideas to know

**Counting in the database, not in code.** `StatusCounts` runs `SELECT status, COUNT(*) ... GROUP BY
status`: one small query whether there are 10 tasks or 100,000. Loading all tasks and counting them
in Go would get slower with every task.

**Every status is present, also with 0.** The handler lists all statuses, so the page needs no
"does this key exist?" checks and a bar for an empty status is simply empty.

**Optional data is left out, not faked.** Without `audit.view` the field `recentActivity` is `null`
and the card does not appear. The frontend never guesses permissions: it shows what the server sent.

**Why one request?** The page needs about five pieces of data. One request means one loading state, one
error state and one round trip. The cost is a larger answer, which is fine at this size.

## Files to open and read, in this order

1. `backend/internal/services/dashboard.go`
2. `backend/internal/repositories/tasks.go` (`StatusCounts`)
3. `backend/internal/server/dashboard_test.go`: a member and an admin see different numbers
4. `frontend/src/app/features/workspace-home/`

## Questions you may be asked

**How do you make sure the dashboard does not leak data of other projects?** It uses the same
`ProjectScope` as the lists. A test creates a project the member is not part of, with an overdue task,
and checks that the member's numbers do not include it.

**How would you make the dashboard faster?** Cache it for a short time per user, or keep
precomputed counters. At this size grouped queries with indexes are enough.

**Why group by in SQL?** The database is built for counting; sending all rows to the server to count them
wastes time and memory.

## Try it yourself

1. Sign in as the Organization Admin and as Priya (a Team Member). Compare the numbers.
2. Make a task overdue (a due date in the past). Which blocks change?
3. Remove "View audit log" from a role. What happens to the Recent activity card?
