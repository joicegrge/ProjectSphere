# Part 12: The CI pipeline

**CI (Continuous Integration)** means that every push is checked automatically. The instructions are in
`.github/workflows/ci.yml`, and GitHub Actions follows them on a fresh computer.

## The four jobs

| Job | Steps | Fails when |
|---|---|---|
| Backend | PostgreSQL, `gofmt`, `go vet`, `go test` | code is not formatted, or a backend test fails |
| Frontend | `npm ci`, format check, tests, build | formatting, a test or the build fails |
| End to end | starts the app and uses it in a browser | the whole story does not work |
| Docker | `docker compose build` | an image cannot be built |

Jobs run at the same time, except "End to end", which waits for the first two (`needs:`). There is no
point in a slow browser test when a fast test already failed.

## Reading a result

Open the **Actions** tab of the repository. A green tick means all passed. For a red cross, open the job
and then the red step: the message is there. A failed end-to-end run also keeps a report you can download.

## Questions you may be asked

**Why does CI run on a fresh computer?** To find what only works on your own machine.

**Are there passwords in the file?** Only for empty databases that live for a few minutes. Real secrets
would be stored in the repository's *Secrets* settings, never in the file.

**What would you add?** Automatic deployment after a green run (that is CD), a security scan of the
dependencies, and a rule that `main` only accepts changes with a green run.
