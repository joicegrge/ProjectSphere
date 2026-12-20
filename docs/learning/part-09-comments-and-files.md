# Part 9: Comments and files

## What was built

On every task page, two new cards:

| Card | What it does |
|---|---|
| Comments | read the discussion, write a comment, edit your own, delete |
| Files | upload a file, download it, delete it |

## The rules

**Who sees them?** Everybody who can see the task (Part 7 and 8). A task you cannot see has no
comments and no files for you: the answer is 404, the same as for a task that does not exist.

| Action | Rule |
|---|---|
| Write a comment | permission `comment.create` |
| Edit a comment | only its author |
| Delete a comment | its author, or the manager of the project, or the Organization Admin |
| Upload a file | permission `file.upload` |
| Delete a file | whoever uploaded it, or the manager of the project, or the Organization Admin |
| Download a file | everybody who sees the task |

## File upload is a security topic

An upload is a stranger sending you bytes. Each defence below has a test in
`backend/internal/server/collaboration_test.go`.

1. **The file name is never a path.** A file is saved as `<uploads>/<organization ID>/<random ID>`.
   The user's name for it (`..\..\evil.png`) is cut down to `evil.png`, kept only to display, and
   never used to find the file. So nobody can write outside the folder, and the files of two
   organizations never meet.
2. **Allow-list of types.** Only documents, images, text and zip files. No `.exe`, no `.html`, no
   `.svg`, because these can run in the browser.
3. **The content is checked, not only the name.** The first 512 bytes are looked at
   (`http.DetectContentType`). A program renamed to `photo.png` is refused.
4. **The size limit is the platform setting** (Part 5), enforced in three places: the announced size,
   a cap on the request while it is read, and a counter while the file is written. A lying client
   cannot fill the disk.
5. **Half files do not exist.** The file is written to a temporary name and renamed at the end.
6. **Download goes through the API.** There is no public folder. The record is found with the
   same visibility rule as the task, then the file is sent with `Content-Disposition: attachment`
   (the browser saves it, never opens it) and `X-Content-Type-Options: nosniff`.
7. **No leftovers.** Deleting a file, a task or a project also removes the files from the disk.

## Ideas to know

**Why does the frontend download with `HttpClient` and a blob?** A plain link `<a href>` cannot carry
the `Authorization` header, so the server would not know who asks. The app fetches the file with the
token, makes a temporary address for it in the browser, and "clicks" it to save.

**Why is `FileStore` an interface?** The services only know "save, path, remove". Today it is a
folder; tomorrow it could be a cloud bucket, with no change in the rules. The tests also give each test its own
temporary folder.

**Disk and database can disagree.** The database can roll back, the disk cannot. So the file is written
first and removed again if the record fails. On delete, the record goes first and the file after: the
worst case is a file nobody can reach, never a record pointing to nothing.

## Files to open and read, in this order

1. `backend/internal/services/attachments.go`: the upload steps, numbered
2. `backend/internal/storage/local.go`: path from IDs, size counting, temporary name
3. `backend/internal/handlers/attachments.go`: the download headers
4. `backend/internal/server/collaboration_test.go`: the attacks
5. `frontend/src/app/features/tasks/task-files.ts`

## Questions you may be asked

**How do you prevent a path traversal upload?** The name from the user is never used as a path. Files
are stored under random IDs that the server makes.

**What if someone uploads `virus.exe` renamed to `photo.png`?** The extension is on the allow-list, but the
content is checked as well, and a program is not an image: 422.

**Can a user guess a download URL?** Even with the right ID, the server checks that the user may see
the task, and filters by organization. Otherwise 404.

**Why `nosniff` and `attachment`?** Browsers sometimes guess a type and run an uploaded page. These two
headers stop that.

## Try it yourself

1. Open a task. Write a comment as a Team Member, then sign in as the manager: can they edit it? Delete it?
2. Upload a `.txt` file. Rename a `.exe` to `.png` and upload it. What does the page say?
3. In the platform settings (Super Admin) set the upload limit to 1 MB and upload a bigger file.
4. Open the `uploads` folder in `backend`. What do the names look like?
