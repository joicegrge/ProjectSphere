-- +goose Up
-- create "tenants" table
CREATE TABLE "tenants" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "name" character varying NOT NULL, "code" character varying NOT NULL, "contact_name" character varying NOT NULL, "contact_email" character varying NOT NULL, "contact_phone" character varying NOT NULL DEFAULT '', "address" character varying NOT NULL DEFAULT '', "website" character varying NOT NULL DEFAULT '', "status" character varying NOT NULL DEFAULT 'active', PRIMARY KEY ("id"), CONSTRAINT "tenants_status_valid" CHECK ((status)::text = ANY ((ARRAY['active'::character varying, 'inactive'::character varying])::text[])));
-- create index "tenant_status" to table: "tenants"
CREATE INDEX "tenant_status" ON "tenants" ("status");
-- create index "tenants_code_key" to table: "tenants"
CREATE UNIQUE INDEX "tenants_code_key" ON "tenants" ("code");
-- create "users" table
CREATE TABLE "users" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "full_name" character varying NOT NULL, "email" character varying NOT NULL, "password_hash" character varying NOT NULL, "role" character varying NOT NULL, "status" character varying NOT NULL DEFAULT 'active', "job_title" character varying NOT NULL DEFAULT '', "phone" character varying NOT NULL DEFAULT '', "token_version" bigint NOT NULL DEFAULT 1, "last_login_at" timestamptz NULL, "tenant_id" uuid NULL, PRIMARY KEY ("id"), CONSTRAINT "users_tenants_tenant" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "users_email_lowercase" CHECK ((email)::text = lower((email)::text)), CONSTRAINT "users_role_valid" CHECK ((role)::text = ANY ((ARRAY['super_admin'::character varying, 'org_admin'::character varying, 'project_manager'::character varying, 'team_member'::character varying])::text[])), CONSTRAINT "users_status_valid" CHECK ((status)::text = ANY ((ARRAY['active'::character varying, 'inactive'::character varying])::text[])), CONSTRAINT "users_tenant_matches_role" CHECK (((role)::text = 'super_admin'::text) = (tenant_id IS NULL)));
-- create index "user_tenant_id_role" to table: "users"
CREATE INDEX "user_tenant_id_role" ON "users" ("tenant_id", "role");
-- create index "user_tenant_id_status" to table: "users"
CREATE INDEX "user_tenant_id_status" ON "users" ("tenant_id", "status");
-- create index "users_email_key" to table: "users"
CREATE UNIQUE INDEX "users_email_key" ON "users" ("email");
-- create "projects" table
CREATE TABLE "projects" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "name" character varying NOT NULL, "description" text NOT NULL DEFAULT '', "status" character varying NOT NULL DEFAULT 'planning', "priority" character varying NOT NULL DEFAULT 'medium', "start_date" date NOT NULL, "end_date" date NULL, "tenant_id" uuid NOT NULL, "manager_id" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "projects_tenants_tenant" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "projects_users_manager" FOREIGN KEY ("manager_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "projects_dates_in_order" CHECK ((end_date IS NULL) OR (end_date >= start_date)), CONSTRAINT "projects_priority_valid" CHECK ((priority)::text = ANY ((ARRAY['low'::character varying, 'medium'::character varying, 'high'::character varying, 'urgent'::character varying])::text[])), CONSTRAINT "projects_status_valid" CHECK ((status)::text = ANY ((ARRAY['planning'::character varying, 'active'::character varying, 'on_hold'::character varying, 'completed'::character varying, 'cancelled'::character varying])::text[])));
-- create index "project_manager_id" to table: "projects"
CREATE INDEX "project_manager_id" ON "projects" ("manager_id");
-- create index "project_tenant_id_created_at" to table: "projects"
CREATE INDEX "project_tenant_id_created_at" ON "projects" ("tenant_id", "created_at");
-- create index "project_tenant_id_status" to table: "projects"
CREATE INDEX "project_tenant_id_status" ON "projects" ("tenant_id", "status");
-- create "tasks" table
CREATE TABLE "tasks" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "title" character varying NOT NULL, "description" text NOT NULL DEFAULT '', "status" character varying NOT NULL DEFAULT 'todo', "priority" character varying NOT NULL DEFAULT 'medium', "due_date" date NULL, "completed_at" timestamptz NULL, "project_id" uuid NOT NULL, "tenant_id" uuid NOT NULL, "assignee_id" uuid NULL, "created_by_id" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "tasks_projects_tasks" FOREIGN KEY ("project_id") REFERENCES "projects" ("id") ON UPDATE NO ACTION ON DELETE CASCADE, CONSTRAINT "tasks_tenants_tenant" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "tasks_users_assignee" FOREIGN KEY ("assignee_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "tasks_users_created_by" FOREIGN KEY ("created_by_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "tasks_completed_at_matches_status" CHECK (((status)::text = 'done'::text) = (completed_at IS NOT NULL)), CONSTRAINT "tasks_priority_valid" CHECK ((priority)::text = ANY ((ARRAY['low'::character varying, 'medium'::character varying, 'high'::character varying, 'urgent'::character varying])::text[])), CONSTRAINT "tasks_status_valid" CHECK ((status)::text = ANY ((ARRAY['todo'::character varying, 'in_progress'::character varying, 'in_review'::character varying, 'done'::character varying])::text[])));
-- create index "task_assignee_id_status" to table: "tasks"
CREATE INDEX "task_assignee_id_status" ON "tasks" ("assignee_id", "status");
-- create index "task_project_id_status" to table: "tasks"
CREATE INDEX "task_project_id_status" ON "tasks" ("project_id", "status");
-- create index "task_tenant_id_due_date" to table: "tasks"
CREATE INDEX "task_tenant_id_due_date" ON "tasks" ("tenant_id", "due_date");
-- create index "task_tenant_id_status" to table: "tasks"
CREATE INDEX "task_tenant_id_status" ON "tasks" ("tenant_id", "status");
-- create "attachments" table
CREATE TABLE "attachments" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "file_name" character varying NOT NULL, "storage_key" character varying NOT NULL, "content_type" character varying NOT NULL, "size_bytes" bigint NOT NULL, "tenant_id" uuid NOT NULL, "uploaded_by_id" uuid NOT NULL, "task_id" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "attachments_tasks_attachments" FOREIGN KEY ("task_id") REFERENCES "tasks" ("id") ON UPDATE NO ACTION ON DELETE CASCADE, CONSTRAINT "attachments_tenants_tenant" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "attachments_users_uploaded_by" FOREIGN KEY ("uploaded_by_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "attachments_size_positive" CHECK (size_bytes > 0));
-- create index "attachment_task_id_created_at" to table: "attachments"
CREATE INDEX "attachment_task_id_created_at" ON "attachments" ("task_id", "created_at");
-- create index "attachments_storage_key_key" to table: "attachments"
CREATE UNIQUE INDEX "attachments_storage_key_key" ON "attachments" ("storage_key");
-- create "audit_logs" table
CREATE TABLE "audit_logs" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "action" character varying NOT NULL, "entity_type" character varying NOT NULL, "entity_id" uuid NULL, "details" jsonb NULL, "ip_address" character varying NOT NULL DEFAULT '', "tenant_id" uuid NULL, "actor_id" uuid NULL, PRIMARY KEY ("id"), CONSTRAINT "audit_logs_tenants_tenant" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "audit_logs_users_actor" FOREIGN KEY ("actor_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION);
-- create index "auditlog_created_at" to table: "audit_logs"
CREATE INDEX "auditlog_created_at" ON "audit_logs" ("created_at");
-- create index "auditlog_entity_type_entity_id" to table: "audit_logs"
CREATE INDEX "auditlog_entity_type_entity_id" ON "audit_logs" ("entity_type", "entity_id");
-- create index "auditlog_tenant_id_created_at" to table: "audit_logs"
CREATE INDEX "auditlog_tenant_id_created_at" ON "audit_logs" ("tenant_id", "created_at");
-- create "comments" table
CREATE TABLE "comments" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "body" text NOT NULL, "tenant_id" uuid NOT NULL, "author_id" uuid NOT NULL, "task_id" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "comments_tasks_comments" FOREIGN KEY ("task_id") REFERENCES "tasks" ("id") ON UPDATE NO ACTION ON DELETE CASCADE, CONSTRAINT "comments_tenants_tenant" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "comments_users_author" FOREIGN KEY ("author_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION);
-- create index "comment_task_id_created_at" to table: "comments"
CREATE INDEX "comment_task_id_created_at" ON "comments" ("task_id", "created_at");
-- create "notifications" table
CREATE TABLE "notifications" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "type" character varying NOT NULL, "title" character varying NOT NULL, "message" character varying NOT NULL DEFAULT '', "entity_type" character varying NOT NULL DEFAULT '', "entity_id" uuid NULL, "read_at" timestamptz NULL, "tenant_id" uuid NOT NULL, "user_id" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "notifications_tenants_tenant" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "notifications_users_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION);
-- create index "notification_user_id_created_at" to table: "notifications"
CREATE INDEX "notification_user_id_created_at" ON "notifications" ("user_id", "created_at");
-- create index "notification_user_id_read_at" to table: "notifications"
CREATE INDEX "notification_user_id_read_at" ON "notifications" ("user_id", "read_at");
-- create "platform_settings" table
CREATE TABLE "platform_settings" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "key" character varying NOT NULL, "value" character varying NOT NULL DEFAULT '', "description" character varying NOT NULL DEFAULT '', "updated_by_id" uuid NULL, PRIMARY KEY ("id"), CONSTRAINT "platform_settings_users_updated_by" FOREIGN KEY ("updated_by_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION);
-- create index "platform_settings_key_key" to table: "platform_settings"
CREATE UNIQUE INDEX "platform_settings_key_key" ON "platform_settings" ("key");
-- create "project_members" table
CREATE TABLE "project_members" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "project_id" uuid NOT NULL, "tenant_id" uuid NOT NULL, "user_id" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "project_members_projects_members" FOREIGN KEY ("project_id") REFERENCES "projects" ("id") ON UPDATE NO ACTION ON DELETE CASCADE, CONSTRAINT "project_members_tenants_tenant" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "project_members_users_user" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION);
-- create index "projectmember_project_id_user_id" to table: "project_members"
CREATE UNIQUE INDEX "projectmember_project_id_user_id" ON "project_members" ("project_id", "user_id");
-- create index "projectmember_user_id" to table: "project_members"
CREATE INDEX "projectmember_user_id" ON "project_members" ("user_id");
-- create "role_permissions" table
CREATE TABLE "role_permissions" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "role" character varying NOT NULL, "permission" character varying NOT NULL, "tenant_id" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "role_permissions_tenants_tenant" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "role_permissions_permission_valid" CHECK ((permission)::text = ANY ((ARRAY['project.create'::character varying, 'project.update'::character varying, 'project.delete'::character varying, 'project.manage_members'::character varying, 'task.create'::character varying, 'task.update'::character varying, 'task.delete'::character varying, 'comment.create'::character varying, 'file.upload'::character varying, 'audit.view'::character varying])::text[])), CONSTRAINT "role_permissions_role_configurable" CHECK ((role)::text = ANY ((ARRAY['project_manager'::character varying, 'team_member'::character varying])::text[])));
-- create index "rolepermission_tenant_id_role_permission" to table: "role_permissions"
CREATE UNIQUE INDEX "rolepermission_tenant_id_role_permission" ON "role_permissions" ("tenant_id", "role", "permission");
-- create "support_access_grants" table
CREATE TABLE "support_access_grants" ("id" uuid NOT NULL, "created_at" timestamptz NOT NULL, "updated_at" timestamptz NOT NULL, "reason" character varying NOT NULL, "status" character varying NOT NULL DEFAULT 'pending', "decided_at" timestamptz NULL, "expires_at" timestamptz NULL, "tenant_id" uuid NOT NULL, "requested_by_id" uuid NOT NULL, "decided_by_id" uuid NULL, PRIMARY KEY ("id"), CONSTRAINT "support_access_grants_tenants_tenant" FOREIGN KEY ("tenant_id") REFERENCES "tenants" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "support_access_grants_users_decided_by" FOREIGN KEY ("decided_by_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "support_access_grants_users_requested_by" FOREIGN KEY ("requested_by_id") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION, CONSTRAINT "support_access_approval_complete" CHECK (((status)::text <> 'approved'::text) OR ((decided_by_id IS NOT NULL) AND (expires_at IS NOT NULL))), CONSTRAINT "support_access_status_valid" CHECK ((status)::text = ANY ((ARRAY['pending'::character varying, 'approved'::character varying, 'rejected'::character varying, 'revoked'::character varying])::text[])));
-- create index "supportaccessgrant_requested_by_id_status" to table: "support_access_grants"
CREATE INDEX "supportaccessgrant_requested_by_id_status" ON "support_access_grants" ("requested_by_id", "status");
-- create index "supportaccessgrant_tenant_id_status" to table: "support_access_grants"
CREATE INDEX "supportaccessgrant_tenant_id_status" ON "support_access_grants" ("tenant_id", "status");

-- +goose Down
-- reverse: create index "supportaccessgrant_tenant_id_status" to table: "support_access_grants"
DROP INDEX "supportaccessgrant_tenant_id_status";
-- reverse: create index "supportaccessgrant_requested_by_id_status" to table: "support_access_grants"
DROP INDEX "supportaccessgrant_requested_by_id_status";
-- reverse: create "support_access_grants" table
DROP TABLE "support_access_grants";
-- reverse: create index "rolepermission_tenant_id_role_permission" to table: "role_permissions"
DROP INDEX "rolepermission_tenant_id_role_permission";
-- reverse: create "role_permissions" table
DROP TABLE "role_permissions";
-- reverse: create index "projectmember_user_id" to table: "project_members"
DROP INDEX "projectmember_user_id";
-- reverse: create index "projectmember_project_id_user_id" to table: "project_members"
DROP INDEX "projectmember_project_id_user_id";
-- reverse: create "project_members" table
DROP TABLE "project_members";
-- reverse: create index "platform_settings_key_key" to table: "platform_settings"
DROP INDEX "platform_settings_key_key";
-- reverse: create "platform_settings" table
DROP TABLE "platform_settings";
-- reverse: create index "notification_user_id_read_at" to table: "notifications"
DROP INDEX "notification_user_id_read_at";
-- reverse: create index "notification_user_id_created_at" to table: "notifications"
DROP INDEX "notification_user_id_created_at";
-- reverse: create "notifications" table
DROP TABLE "notifications";
-- reverse: create index "comment_task_id_created_at" to table: "comments"
DROP INDEX "comment_task_id_created_at";
-- reverse: create "comments" table
DROP TABLE "comments";
-- reverse: create index "auditlog_tenant_id_created_at" to table: "audit_logs"
DROP INDEX "auditlog_tenant_id_created_at";
-- reverse: create index "auditlog_entity_type_entity_id" to table: "audit_logs"
DROP INDEX "auditlog_entity_type_entity_id";
-- reverse: create index "auditlog_created_at" to table: "audit_logs"
DROP INDEX "auditlog_created_at";
-- reverse: create "audit_logs" table
DROP TABLE "audit_logs";
-- reverse: create index "attachments_storage_key_key" to table: "attachments"
DROP INDEX "attachments_storage_key_key";
-- reverse: create index "attachment_task_id_created_at" to table: "attachments"
DROP INDEX "attachment_task_id_created_at";
-- reverse: create "attachments" table
DROP TABLE "attachments";
-- reverse: create index "task_tenant_id_status" to table: "tasks"
DROP INDEX "task_tenant_id_status";
-- reverse: create index "task_tenant_id_due_date" to table: "tasks"
DROP INDEX "task_tenant_id_due_date";
-- reverse: create index "task_project_id_status" to table: "tasks"
DROP INDEX "task_project_id_status";
-- reverse: create index "task_assignee_id_status" to table: "tasks"
DROP INDEX "task_assignee_id_status";
-- reverse: create "tasks" table
DROP TABLE "tasks";
-- reverse: create index "project_tenant_id_status" to table: "projects"
DROP INDEX "project_tenant_id_status";
-- reverse: create index "project_tenant_id_created_at" to table: "projects"
DROP INDEX "project_tenant_id_created_at";
-- reverse: create index "project_manager_id" to table: "projects"
DROP INDEX "project_manager_id";
-- reverse: create "projects" table
DROP TABLE "projects";
-- reverse: create index "users_email_key" to table: "users"
DROP INDEX "users_email_key";
-- reverse: create index "user_tenant_id_status" to table: "users"
DROP INDEX "user_tenant_id_status";
-- reverse: create index "user_tenant_id_role" to table: "users"
DROP INDEX "user_tenant_id_role";
-- reverse: create "users" table
DROP TABLE "users";
-- reverse: create index "tenants_code_key" to table: "tenants"
DROP INDEX "tenants_code_key";
-- reverse: create index "tenant_status" to table: "tenants"
DROP INDEX "tenant_status";
-- reverse: create "tenants" table
DROP TABLE "tenants";
