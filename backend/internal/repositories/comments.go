package repositories

import (
	"context"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/comment"
	"projectsphere/backend/ent/task"
)

// CommentRepository reads and writes the comments of tasks.
//
// A comment can be seen when its task can be seen. Find therefore takes the
// ProjectScope of the user. ListForTask does not, because the service has already
// checked that the user may see the task. Every method filters by the tenant ID.
type CommentRepository struct{ client *ent.Client }

// ListForTask returns one page of the comments of a task, oldest first, and the total.
func (r *CommentRepository) ListForTask(ctx context.Context, tenantID, taskID uuid.UUID, paging Paging) ([]*ent.Comment, int, error) {
	query := r.client.Comment.Query().Where(comment.TenantID(tenantID), comment.TaskID(taskID))
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	comments, err := query.
		Order(comment.ByCreatedAt(), comment.ByID()).
		Offset(paging.offset()).Limit(paging.PageSize).
		WithAuthor().
		All(ctx)
	return comments, total, err
}

// Find loads one comment, with its author and its task, if the scope allows the task.
func (r *CommentRepository) Find(ctx context.Context, scope ProjectScope, id uuid.UUID) (*ent.Comment, error) {
	return r.client.Comment.Query().
		Where(
			comment.ID(id), comment.TenantID(scope.TenantID),
			comment.HasTaskWith(task.HasProjectWith(scope.predicate())),
		).
		WithAuthor().
		WithTask(func(q *ent.TaskQuery) { q.WithProject() }).
		Only(ctx)
}

// Create saves a new comment.
func (r *CommentRepository) Create(ctx context.Context, tenantID, taskID, authorID uuid.UUID, body string) (*ent.Comment, error) {
	return r.client.Comment.Create().
		SetTenantID(tenantID).SetTaskID(taskID).SetAuthorID(authorID).SetBody(body).
		Save(ctx)
}

// Update changes the text and reports whether the comment was found.
func (r *CommentRepository) Update(ctx context.Context, tenantID, id uuid.UUID, body string) (bool, error) {
	count, err := r.client.Comment.Update().
		Where(comment.ID(id), comment.TenantID(tenantID)).
		SetBody(body).
		Save(ctx)
	return count > 0, err
}

// Delete removes a comment and reports whether it was found.
func (r *CommentRepository) Delete(ctx context.Context, tenantID, id uuid.UUID) (bool, error) {
	count, err := r.client.Comment.Delete().
		Where(comment.ID(id), comment.TenantID(tenantID)).
		Exec(ctx)
	return count > 0, err
}
