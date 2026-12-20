package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/repositories"
)

// maxCommentLength is the longest comment. The same limit is in the request check.
const maxCommentLength = 5000

// CommentService holds the rules for the comments on tasks.
//
//   - A comment can be seen by everybody who can see its task.
//   - Writing one needs the permission comment.create.
//   - Only the author may edit a comment.
//   - The author, and whoever runs the project (its manager or the Organization Admin),
//     may delete it.
type CommentService struct {
	store *repositories.Store
	authz *Authorizer
}

// NewCommentService creates the service.
func NewCommentService(store *repositories.Store, authz *Authorizer) *CommentService {
	return &CommentService{store: store, authz: authz}
}

// CommentAccess tells the client which actions the user may do with a comment.
type CommentAccess struct{ Edit, Delete bool }

// CommentView is a comment together with what the user needs to know about it.
type CommentView struct {
	Comment *ent.Comment
	Edited  bool
	Access  CommentAccess
}

// List returns one page of the comments of a task, oldest first.
func (s *CommentService) List(ctx context.Context, identity domain.Identity, tenantID, taskID uuid.UUID, paging repositories.Paging) (Page[CommentView], error) {
	found, err := visibleTask(ctx, s.store, identity, tenantID, taskID)
	if err != nil {
		return Page[CommentView]{}, err
	}
	comments, total, err := s.store.Comments.ListForTask(ctx, tenantID, taskID, paging)
	if err != nil {
		return Page[CommentView]{}, fmt.Errorf("list comments: %w", err)
	}

	items := make([]CommentView, len(comments))
	for i, comment := range comments {
		items[i] = commentView(comment, identity, found.Edges.Project)
	}
	return Page[CommentView]{Items: items, Total: total}, nil
}

// Create adds a comment to a task that the user can see.
func (s *CommentService) Create(ctx context.Context, actor Actor, tenantID, taskID uuid.UUID, body string) (CommentView, error) {
	if err := s.authz.Require(ctx, actor.Identity, domain.PermCommentCreate); err != nil {
		return CommentView{}, err
	}
	found, err := visibleTask(ctx, s.store, actor.Identity, tenantID, taskID)
	if err != nil {
		return CommentView{}, err
	}
	body, err = cleanBody(body)
	if err != nil {
		return CommentView{}, err
	}

	var created *ent.Comment
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		var err error
		if created, err = tx.Comments.Create(ctx, tenantID, taskID, actor.UserID, body); err != nil {
			return err
		}
		// The history says that a comment was written, but not what it says.
		if err := tx.Audit.Record(ctx, commentEntry(actor, tenantID, created.ID, "comment.created",
			map[string]any{"task": found.Title})); err != nil {
			return err
		}
		// The assignee and the creator of the task follow the discussion.
		return notify(ctx, tx, tenantID, actor.UserID, Alert{
			Type: "comment.added", Title: "New comment on a task", Message: found.Title,
			EntityType: "task", EntityID: taskID,
		}, found.AssigneeID, &found.CreatedByID)
	})
	if err != nil {
		return CommentView{}, fmt.Errorf("create comment: %w", err)
	}
	return s.get(ctx, actor.Identity, tenantID, created.ID)
}

// Update changes the text of a comment. Only its author may do this.
func (s *CommentService) Update(ctx context.Context, actor Actor, tenantID, id uuid.UUID, body string) (CommentView, error) {
	existing, err := s.find(ctx, actor.Identity, tenantID, id)
	if err != nil {
		return CommentView{}, err
	}
	if existing.AuthorID != actor.UserID {
		return CommentView{}, apperror.Forbidden("You can only edit your own comments.")
	}
	body, err = cleanBody(body)
	if err != nil {
		return CommentView{}, err
	}

	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if _, err := tx.Comments.Update(ctx, tenantID, id, body); err != nil {
			return err
		}
		return tx.Audit.Record(ctx, commentEntry(actor, tenantID, id, "comment.updated", nil))
	})
	if err != nil {
		return CommentView{}, fmt.Errorf("update comment: %w", err)
	}
	return s.get(ctx, actor.Identity, tenantID, id)
}

// Delete removes a comment.
func (s *CommentService) Delete(ctx context.Context, actor Actor, tenantID, id uuid.UUID) error {
	existing, err := s.find(ctx, actor.Identity, tenantID, id)
	if err != nil {
		return err
	}
	if !commentView(existing, actor.Identity, existing.Edges.Task.Edges.Project).Access.Delete {
		return apperror.Forbidden("You cannot delete this comment.")
	}
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if _, err := tx.Comments.Delete(ctx, tenantID, id); err != nil {
			return err
		}
		return tx.Audit.Record(ctx, commentEntry(actor, tenantID, id, "comment.deleted", nil))
	})
	if err != nil {
		return fmt.Errorf("delete comment: %w", err)
	}
	return nil
}

// find loads a comment of a task that the user may see. Any other comment answers
// "not found".
func (s *CommentService) find(ctx context.Context, identity domain.Identity, tenantID, id uuid.UUID) (*ent.Comment, error) {
	found, err := s.store.Comments.Find(ctx, scopeOf(identity, tenantID), id)
	if ent.IsNotFound(err) {
		return nil, apperror.NotFound("This comment does not exist.")
	}
	if err != nil {
		return nil, fmt.Errorf("load comment: %w", err)
	}
	return found, nil
}

func (s *CommentService) get(ctx context.Context, identity domain.Identity, tenantID, id uuid.UUID) (CommentView, error) {
	found, err := s.find(ctx, identity, tenantID, id)
	if err != nil {
		return CommentView{}, err
	}
	return commentView(found, identity, found.Edges.Task.Edges.Project), nil
}

// commentView works out what the user may do with a comment.
func commentView(comment *ent.Comment, identity domain.Identity, project *ent.Project) CommentView {
	author := comment.AuthorID == identity.UserID
	return CommentView{
		Comment: comment,
		// A comment that was changed later has an update time after its creation time.
		Edited: comment.UpdatedAt.Sub(comment.CreatedAt) > time.Second,
		Access: CommentAccess{Edit: author, Delete: author || canManage(identity, project)},
	}
}

// cleanBody trims a comment and checks it again. The request check does the same, but
// the service must not depend on it.
func cleanBody(body string) (string, error) {
	body = strings.TrimSpace(body)
	switch {
	case body == "":
		return "", apperror.Validation(map[string]string{"body": "Write something first."})
	case len([]rune(body)) > maxCommentLength:
		return "", apperror.Validation(map[string]string{"body": "A comment can have at most 5000 characters."})
	}
	return body, nil
}

// visibleTask loads a task that the user may see, with its project.
func visibleTask(ctx context.Context, store *repositories.Store, identity domain.Identity, tenantID, taskID uuid.UUID) (*ent.Task, error) {
	found, err := store.Tasks.Find(ctx, scopeOf(identity, tenantID), taskID)
	if ent.IsNotFound(err) {
		return nil, apperror.NotFound("This task does not exist.")
	}
	if err != nil {
		return nil, fmt.Errorf("load task: %w", err)
	}
	return found, nil
}

// commentEntry prepares the history entry for an action on a comment.
func commentEntry(actor Actor, tenantID, commentID uuid.UUID, action string, details map[string]any) repositories.AuditEntry {
	return repositories.AuditEntry{
		TenantID: &tenantID, ActorID: &actor.UserID, Action: action,
		EntityType: "comment", EntityID: &commentID, Details: details, IPAddress: actor.IPAddress,
	}
}
