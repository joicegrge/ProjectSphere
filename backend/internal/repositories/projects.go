package repositories

import (
	"context"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/project"
	"projectsphere/backend/ent/task"
)

// ProjectRepository reads and writes projects.
type ProjectRepository struct{ client *ent.Client }

// Newest returns the latest projects of an organization.
func (r *ProjectRepository) Newest(ctx context.Context, tenantID uuid.UUID, limit int) ([]*ent.Project, error) {
	return r.client.Project.Query().
		Where(project.TenantID(tenantID)).
		Order(ent.Desc(project.FieldCreatedAt)).Limit(limit).
		All(ctx)
}

// Count returns the number of projects of an organization.
func (r *ProjectRepository) Count(ctx context.Context, tenantID uuid.UUID) (int, error) {
	return r.client.Project.Query().Where(project.TenantID(tenantID)).Count(ctx)
}

// CountTasks returns the number of tasks of an organization.
func (r *ProjectRepository) CountTasks(ctx context.Context, tenantID uuid.UUID) (int, error) {
	return r.client.Task.Query().Where(task.TenantID(tenantID)).Count(ctx)
}
