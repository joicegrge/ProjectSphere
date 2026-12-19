# Part 4: Layout and shared components (frontend)

## What was built

The frame around every page after login, and the building blocks that all later pages use.

![Platform dashboard](../screenshots/platform-dashboard.jpg)

## How a page is put together

```
App                    current page + messages in the corner
 '-- Shell             sidebar, header, and a place for the page
      '-- Dashboard, Projects, Tasks, ...
```

`/platform` and `/workspace` both use the same `Shell`. When you move from Dashboard to
Projects, only the inner page changes. The sidebar stays. These are called **child
routes**, and the guard on the parent protects all of them.

## The menu depends on the user

`navigation.ts` lists all entries. `menuFor(user)` keeps those that fit the role and the
permissions:

| | Super Admin | Org Admin | Project Manager | Team Member |
|---|---|---|---|---|
| Platform pages | yes | | | |
| Dashboard, Projects, Tasks, Notifications | | yes | yes | yes |
| Users, Organization | | yes | | |
| Audit log | | yes | with permission | with permission |

Hiding an entry is not security. The route guard stops people who type the address, and
the backend stops everyone else.

## The shared components

| Component | Purpose |
|---|---|
| `DataTable` | every list: sorting, loading, error and empty states, cards on phones |
| `Pagination` | "Showing 11–20 of 42", previous and next |
| `StatusBadge` | coloured label for statuses and priorities |
| `FormField` | label and error message around an input |
| `Dialog`, `ConfirmDialog` | forms and questions on top of the page |
| `ToastService` | short result messages, such as "Saved." |
| `StatCard`, `PageHeader`, `EmptyState`, `Icon` | small pieces of pages |

The table with sample data:

![Shared table](../screenshots/shared-table.jpg)

## Ideas to know

**Input and output.** Data goes into a component through inputs. Events come out through
outputs. The table does not load data. It shows `rows` and reports `sortChange`.

**Computed signal.** A value that follows from other signals. `initials` changes by
itself when the user changes.

**Content projection.** `<ng-content>` is a hole that the parent fills. `FormField` draws
the label, and the page puts any input inside.

**Generic type.** `DataTable<T>` works with projects, users or tasks, and TypeScript
still checks the columns of each.

**Responsive design.** Media queries change the layout by width. Below 960px the sidebar
slides in, and below 720px table rows become cards.

## Files to open and read, in this order

1. `frontend/src/app/app.routes.ts`: parent and child routes
2. `frontend/src/app/layout/navigation.ts`: the menu
3. `frontend/src/app/layout/shell/shell.ts` and `shell.html`
4. `frontend/src/app/shared/data-table/data-table.ts`
5. `frontend/src/app/shared/form-field/form-errors.ts`

## Questions you may be asked

**Why build your own table and not use a library?** We need only a few features, and
this way the design matches exactly and nothing unused is downloaded. For editing in
cells or thousands of visible rows, a library would be the better choice.

**Why does the backend sort, and not the table?** The browser has only one page of rows.
Sorting those ten would give a wrong order for the whole list.

**What did you do for accessibility?** The menu and dialogs work with the keyboard, focus
returns to where it was, a "Skip to content" link jumps over the menu, errors are
connected to their fields, and a status is never shown by colour alone.

**Why use the browser's `<dialog>`?** It keeps the keyboard focus inside, closes with
Escape and blocks the page behind it. Writing this by hand is easy to get wrong.

## Try it yourself

1. Add a menu entry "Help" for all organization members. Which two files do you change?
2. Make the window narrow and watch the sidebar. Find the line in `shell.scss` that
   decides when it changes.
3. Give the priority "high" the colour of "urgent" in `status-badge.ts`. Then undo it.
