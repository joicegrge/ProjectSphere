# Database ER diagram

12 tables. GitHub shows the diagram below as a picture.

How to read a line: `||--o{` means "one has many", and `|o--o{` means the link is
optional. PK is the primary key, FK a foreign key and UK a unique value.

```mermaid
erDiagram
    tenants |o--o{ users : "employs"
    tenants ||--o{ role_permissions : "configures"
    tenants ||--o{ projects : "owns"
    tenants ||--o{ support_access_grants : "decides on"
    users ||--o{ projects : "manages"
    projects ||--o{ project_members : "has"
    users ||--o{ project_members : "joins"
    projects ||--o{ tasks : "contains"
    users |o--o{ tasks : "is assigned"
    tasks ||--o{ comments : "has"
    users ||--o{ comments : "writes"
    tasks ||--o{ attachments : "has"
    users ||--o{ attachments : "uploads"
    users ||--o{ notifications : "receives"
    users |o--o{ audit_logs : "causes"
    users ||--o{ support_access_grants : "requests"
    users |o--o{ platform_settings : "updates"

    tenants {
        uuid id PK
        varchar name
        varchar code UK
        varchar contact_name
        varchar contact_email
        varchar contact_phone
        varchar address
        varchar website
        varchar status
        timestamptz created_at
        timestamptz updated_at
    }
    users {
        uuid id PK
        uuid tenant_id FK "empty for a Super Admin"
        varchar full_name
        varchar email UK
        varchar password_hash
        varchar recovery_code_hash
        varchar totp_secret
        boolean totp_enabled
        bigint totp_last_step
        varchar role
        varchar status
        varchar job_title
        varchar phone
        bigint token_version
        timestamptz last_login_at
        timestamptz created_at
        timestamptz updated_at
    }
    role_permissions {
        uuid id PK
        uuid tenant_id FK
        varchar role
        varchar permission
        timestamptz created_at
    }
    projects {
        uuid id PK
        uuid tenant_id FK
        uuid manager_id FK
        varchar name
        text description
        varchar status
        varchar priority
        date start_date
        date end_date
        timestamptz created_at
        timestamptz updated_at
    }
    project_members {
        uuid id PK
        uuid tenant_id FK
        uuid project_id FK
        uuid user_id FK
        timestamptz created_at
    }
    tasks {
        uuid id PK
        uuid tenant_id FK
        uuid project_id FK
        uuid assignee_id FK "optional"
        uuid created_by_id FK
        varchar title
        text description
        varchar status
        varchar priority
        date due_date
        timestamptz completed_at
        timestamptz created_at
        timestamptz updated_at
    }
    comments {
        uuid id PK
        uuid tenant_id FK
        uuid task_id FK
        uuid author_id FK
        text body
        timestamptz created_at
        timestamptz updated_at
    }
    attachments {
        uuid id PK
        uuid tenant_id FK
        uuid task_id FK
        uuid uploaded_by_id FK
        varchar file_name
        varchar storage_key UK
        varchar content_type
        bigint size_bytes
        timestamptz created_at
    }
    notifications {
        uuid id PK
        uuid tenant_id FK
        uuid user_id FK
        varchar type
        varchar title
        varchar message
        varchar entity_type
        uuid entity_id
        timestamptz read_at
        timestamptz created_at
    }
    audit_logs {
        uuid id PK
        uuid tenant_id FK "empty for platform actions"
        uuid actor_id FK "optional"
        varchar action
        varchar entity_type
        uuid entity_id
        jsonb details
        varchar ip_address
        timestamptz created_at
    }
    platform_settings {
        uuid id PK
        varchar key UK
        varchar value
        varchar description
        uuid updated_by_id FK "optional"
        timestamptz created_at
        timestamptz updated_at
    }
    support_access_grants {
        uuid id PK
        uuid tenant_id FK
        uuid requested_by_id FK
        uuid decided_by_id FK "optional"
        varchar reason
        varchar status
        timestamptz decided_at
        timestamptz expires_at
        timestamptz created_at
        timestamptz updated_at
    }
```

To keep the picture readable, these lines are not drawn: `project_members`, `tasks`,
`comments`, `attachments`, `notifications` and `audit_logs` also link to `tenants`
through `tenant_id`, and a task has a second link to `users` for its creator.

## Rules the database enforces itself

| Rule | Where |
|---|---|
| An email belongs to one account, always in lowercase | `users` |
| Only a Super Admin has no tenant, and never has one | `users` |
| Roles, statuses, priorities and permissions come from fixed lists | all tables that use them |
| A project cannot end before it starts | `projects` |
| A user joins a project only once | `project_members` |
| A task has a completion time only if it is done | `tasks` |
| Organization Admin permissions cannot be reduced | `role_permissions` |
| Support access needs an approver and an end time | `support_access_grants` |

## What happens on delete

- Deleting a **project** deletes its members and tasks. Deleting a **task** deletes its
  comments and attachment records.
- **Tenants and users** are deactivated and not deleted, so history stays complete.
- **Audit logs** remain after the record they describe is gone.
