---
name: verify-tenant-isolation
description: Checks that one organization cannot read or change another organization's data. Use after adding or changing any endpoint, query or file download that touches tenant data.
---

# Verify tenant isolation

Use two organizations, A and B, each with its own users and records.

1. **Read the code.** Trace the tenant ID from the JWT middleware to the query. It
   must never come from the URL, query, header or body.
2. **Attack each endpoint as a user of A**, using IDs that belong to B:
   - get, update and delete return 404, and B's record is unchanged
   - lists, search, counts and dashboards contain nothing from B
   - creating or updating with B's user or project ID is rejected
   - files of B cannot be downloaded
3. **Check roles**: every role that is not allowed receives 403, and a request
   without a valid token receives 401.
4. **Check Super Admin**: no access to tenant business records without authorization.
5. **Check deactivation**: users of a deactivated tenant lose access, even with a
   token that has not expired.

Every check becomes an automated test. Report any failure before other work.
