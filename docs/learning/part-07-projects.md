# Part 7: Projects

## What was built

| Page | Who | What it does |
|---|---|---|
| Projects | everybody in an organization | the projects you may see, with search, filters, sorting and pages |
| New project / Edit | with the permission | name, description, status, priority, dates and manager |
| Project detail | the people who may see it | details, members, progress; add and remove members; delete |

![Project list on a phone](../screenshots/projects-mobile.jpg)
![Project detail on a phone](../screenshots/project-detail-mobile.jpg)

## Two kinds of rules

Until now, the rule was "which role may call this endpoint". Projects add rules about the
object itself. Both are checked in `services/projects.go`, on every request.

**1. Visibility: which projects can you see?**

| Role | Sees |
|---|---|
| Organization Admin | every project of the organization |
| Project Manager | projects they manage, and projects they joined |
| Team Member | projects they joined |

A project you cannot see answers 404, exactly like one that does not exist. The database query
itself is limited (`ProjectScope` in the repository), so an invisible project is never even
loaded.

**2. Permission: may you change it?** Changing a project takes **both** of these:

```
  you manage this project (or you are the Organization Admin)
  AND  you have the permission  (project.update, project.delete, project.manage_members)
```

The order of the checks matters, and it decides the answer the user gets:

```
not visible  ->  404  "This project does not exist."
visible, but you are not the manager  ->  403  "Only the manager of this project can do this."
manager, but the permission was removed  ->  403
```

The permissions are read from the database on every request (`Authorizer`), so when the
administrator switches one off, it stops working at once, even for people who are signed in.
The test `TestRemovedPermissionStopsWorkingAtOnce` shows this with one token.

## More rules

- **A Project Manager can only create projects that they manage.** Only the administrator may
  choose another manager. The same applies when editing.
- **A manager must be an active Project Manager or Organization Admin.** A Team Member, an
  inactive user and a user from another organization all get the same message, so nothing leaks.
- **Dates:** `2026-12-31`, and the end cannot be before the start. They are checked in the
  service, because the check involves two fields.
- **Members:** each person once, never the manager, only active people of the same organization.
  The unique index in the database also stops two requests at the same moment.
- **Deleting a project** deletes its members, tasks and comments, because of the cascade rules
  from Part 1. The history keeps the project's name.

## The access flags

`GET /projects/{id}` returns `access: { edit, delete, manageMembers }`. The page uses them to
decide which buttons to show. They are calculated by the same rules as the actions. This is
better than guessing in Angular, because there is only one copy of each rule. The server still
checks again when the action arrives.

## Ideas to know

**Object-level authorization.** Checking the role is not enough when many people share a feature.
The question is also "does this user have access to this record?". It is one of the most common
security mistakes, because every endpoint that takes an ID needs it.

**Sorting by importance.** Sorting priorities alphabetically gives high, low, medium, urgent.
`rankOrder` builds `CASE priority WHEN 'low' THEN 0 ...` so that urgent comes first. The values
come from constants of the program, never from the request.

**Counts without N+1 queries.** The list needs the member count and task numbers of ten projects.
One grouped query for all ten (`GROUP BY project_id`) replaces ten separate queries.

**The people directory** (`GET /people`) feeds the pickers. Every member of the organization may use
it, so it returns only names, roles and job titles: no email and no phone number.

## Files to open and read, in this order

1. `backend/internal/services/projects.go`: visibility, manager rule and permission
2. `backend/internal/services/authorizer.go`: permissions from the database
3. `backend/internal/repositories/projects.go`: `ProjectScope` and the sorting
4. `backend/internal/server/projects_test.go`: the attacks
5. `frontend/src/app/features/projects/project-detail.ts`

## Questions you may be asked

**A Team Member knows the ID of a project they are not part of. What happens?** The query includes
the visibility condition, so the project is not found: 404, the same as for a made-up ID.

**What is the difference between 403 and 404 here?** 404 means "you may not even know this
exists", used for projects you cannot see. 403 means "you can see it, but you may not do this", for a
member who tries to edit.

**Why check the permission on every request and not put it in the token?** A token keeps its
content until it expires. A removed permission would still work for hours.

**Why can a Project Manager not choose the manager?** Otherwise they could create a project for
somebody else, which would also hand that person work they did not agree to.

## Try it yourself

1. Sign in as `manager@acme.test` and create a project. Sign in as `admin@acme.test`. Why does the
   administrator see it, and what does the "Delete" button depend on?
2. As the administrator, switch off "Edit projects" for Project Managers. As the manager, refresh
   the project page. Which button disappeared, and where does the page get that information?
3. In `projects.go`, swap the order of the visibility check and the manager check in `authorize`.
   Which test fails, and why does the order matter?
