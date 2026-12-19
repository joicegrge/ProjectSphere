---
name: add-frontend-feature
description: Steps for adding an Angular page or feature to ProjectSphere. Use when building a screen from a supplied design.
---

# Add a frontend feature

1. Study the supplied design. Put new colours and spacing in `styles/_tokens.scss`.
2. Add typed interfaces that match the Go DTOs exactly.
3. Add a service for the API calls. Components never use `HttpClient` directly.
4. For a list, use `listLoader`, `DataTable` and `Pagination`. Forms need `[formGroup]`.
5. Create the standalone component in `features/<name>/` with separate `.ts`,
   `.html`, `.scss` and `.spec.ts` files. Reuse `shared/` components first.
6. Keep state in signals. Use reactive forms, and show validation messages next to
   the field they belong to.
7. Handle loading, error, empty and success. Disable the submit button while saving.
8. Add a lazy route with the right guard, and a menu entry for the allowed roles.
9. Check keyboard use, labels, and layouts at 375px, 768px and 1280px wide.
10. Test the form rules and the main states.

Finish with `npm run format`, `npm run build` and `npm test -- --watch=false`.
