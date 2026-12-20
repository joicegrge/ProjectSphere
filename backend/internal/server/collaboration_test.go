package server

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"projectsphere/backend/internal/dto"
)

// pngBytes is the start of a real PNG file: enough for the content check.
var pngBytes = append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0}, 64)...)

// upload sends a multipart upload of one file.
func (a *testApp) upload(token string, taskID uuid.UUID, name string, content []byte) *httptest.ResponseRecorder {
	a.t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", name)
	if err != nil {
		a.t.Fatal(err)
	}
	_, _ = part.Write(content)
	_ = form.Close()

	request := httptest.NewRequest("POST", a.taskPath(taskID)+"/attachments", &body)
	request.Header.Set("Content-Type", form.FormDataContentType())
	request.Header.Set("Authorization", "Bearer "+token)
	recorder := httptest.NewRecorder()
	a.router.ServeHTTP(recorder, request)
	return recorder
}

// filesOnDisk counts the stored files of everybody.
func (a *testApp) filesOnDisk() int {
	count := 0
	_ = filepath.WalkDir(a.uploadDir, func(_ string, entry os.DirEntry, _ error) error {
		if entry != nil && !entry.IsDir() {
			count++
		}
		return nil
	})
	return count
}

func TestCollaborationEndpointsAreOnlyForMembersOfAnOrganization(t *testing.T) {
	app := newTestApp(t)
	root := app.login("root@platform.test").Token
	id := uuid.NewString()
	for _, e := range []struct{ method, path string }{
		{"GET", "/api/v1/tasks/" + id + "/comments"}, {"POST", "/api/v1/tasks/" + id + "/comments"},
		{"PUT", "/api/v1/comments/" + id}, {"DELETE", "/api/v1/comments/" + id},
		{"GET", "/api/v1/tasks/" + id + "/attachments"}, {"POST", "/api/v1/tasks/" + id + "/attachments"},
		{"GET", "/api/v1/attachments/" + id + "/download"}, {"DELETE", "/api/v1/attachments/" + id},
	} {
		expectStatus(t, app.do(e.method, e.path, "", ""), http.StatusUnauthorized)
		expectStatus(t, app.do(e.method, e.path, root, "{}"), http.StatusForbidden) // Super Admin has no organization
	}
}

func TestComments(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)
	task := app.createTask(f.manager, f.project.ID, nil)
	path := app.taskPath(task.ID) + "/comments"

	// A member writes a comment, and it is listed with who wrote it.
	created := app.send("POST", path, f.member, map[string]any{"body": "  Started today  "})
	expectStatus(t, created, http.StatusCreated)
	comment := decode[dto.CommentResponse](t, created)
	if comment.Body != "Started today" || comment.Author.ID != f.memberID || !comment.Access.Edit || !comment.Access.Delete {
		t.Errorf("comment = %+v", comment)
	}

	// Empty and over-long comments are refused.
	for _, body := range []string{"   ", strings.Repeat("a", 5001)} {
		expectStatus(t, app.send("POST", path, f.member, map[string]any{"body": body}), http.StatusUnprocessableEntity)
	}

	// Only the author edits. The manager of the project may delete but not edit.
	one := "/api/v1/comments/" + comment.ID.String()
	expectStatus(t, app.send("PUT", one, f.manager, map[string]any{"body": "Changed"}), http.StatusForbidden)
	managerView := decode[dto.CommentPage](t, app.do("GET", path, f.manager, ""))
	if len(managerView.Items) != 1 || managerView.Items[0].Access.Edit || !managerView.Items[0].Access.Delete {
		t.Errorf("manager access = %+v", managerView.Items)
	}
	edited := decode[dto.CommentResponse](t, app.send("PUT", one, f.member, map[string]any{"body": "Done today"}))
	if edited.Body != "Done today" {
		t.Errorf("edited = %+v", edited)
	}

	// Somebody who cannot see the task cannot see, write or touch its comments: 404.
	expectStatus(t, app.do("GET", path, f.outsider, ""), http.StatusNotFound)
	expectStatus(t, app.send("POST", path, f.outsider, map[string]any{"body": "Hi"}), http.StatusNotFound)
	expectStatus(t, app.send("PUT", one, f.outsider, map[string]any{"body": "Hi"}), http.StatusNotFound)
	expectStatus(t, app.do("DELETE", one, f.outsider, ""), http.StatusNotFound)
	// ... and another organization even less.
	other := app.login("org_admin@globex.test").Token
	expectStatus(t, app.do("GET", path, other, ""), http.StatusNotFound)
	expectStatus(t, app.do("DELETE", one, other, ""), http.StatusNotFound)

	// The manager deletes it.
	expectStatus(t, app.do("DELETE", one, f.manager, ""), http.StatusNoContent)
	if page := decode[dto.CommentPage](t, app.do("GET", path, f.member, "")); page.Total != 0 {
		t.Errorf("comments left: %+v", page)
	}
}

func TestWritingCommentsNeedsThePermission(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)
	task := app.createTask(f.manager, f.project.ID, nil)
	admin := app.adminToken("acme")

	app.setPermissions(admin, "team_member", []string{"file.upload"})
	expectStatus(t, app.send("POST", app.taskPath(task.ID)+"/comments", f.member, map[string]any{"body": "Hi"}), http.StatusForbidden)
	// Reading stays possible.
	expectStatus(t, app.do("GET", app.taskPath(task.ID)+"/comments", f.member, ""), http.StatusOK)
}

func TestUploadAndDownload(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)
	task := app.createTask(f.manager, f.project.ID, nil)

	response := app.upload(f.member, task.ID, "..\\..\\evil/../plan.png", pngBytes)
	expectStatus(t, response, http.StatusCreated)
	file := decode[dto.AttachmentResponse](t, response)
	// Only the plain name is kept, never folders.
	if file.FileName != "plan.png" || file.ContentType != "image/png" || file.SizeBytes != int64(len(pngBytes)) || file.UploadedBy.ID != f.memberID {
		t.Errorf("file = %+v", file)
	}
	if app.filesOnDisk() != 1 {
		t.Errorf("files on disk = %d, want 1", app.filesOnDisk())
	}

	// Anybody who sees the task downloads it, as a saved file that the browser never runs.
	download := app.do("GET", "/api/v1/attachments/"+file.ID.String()+"/download", f.manager, "")
	expectStatus(t, download, http.StatusOK)
	if !bytes.Equal(download.Body.Bytes(), pngBytes) {
		t.Error("the downloaded content is not what was uploaded")
	}
	if got := download.Header().Get("Content-Disposition"); !strings.HasPrefix(got, "attachment;") || !strings.Contains(got, "plan.png") {
		t.Errorf("Content-Disposition = %q", got)
	}
	if download.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("nosniff is missing")
	}

	list := decode[dto.AttachmentListResponse](t, app.do("GET", app.taskPath(task.ID)+"/attachments", f.manager, ""))
	if len(list.Items) != 1 || list.MaxUploadMb != 10 || !list.Items[0].Access.Delete {
		t.Errorf("list = %+v", list)
	}

	// A person who cannot see the task, and another organization, find nothing.
	one := "/api/v1/attachments/" + file.ID.String()
	other := app.login("org_admin@globex.test").Token
	for _, token := range []string{f.outsider, other} {
		expectStatus(t, app.do("GET", one+"/download", token, ""), http.StatusNotFound)
		expectStatus(t, app.do("DELETE", one, token, ""), http.StatusNotFound)
		expectStatus(t, app.do("GET", app.taskPath(task.ID)+"/attachments", token, ""), http.StatusNotFound)
		expectStatus(t, app.upload(token, task.ID, "x.png", pngBytes), http.StatusNotFound)
	}
	if app.filesOnDisk() != 1 {
		t.Error("a stranger changed the files")
	}
}

func TestUploadRejectsBadFiles(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)
	task := app.createTask(f.manager, f.project.ID, nil)

	cases := []struct {
		name, file string
		content    []byte
		status     int
	}{
		{"empty file", "a.txt", nil, http.StatusUnprocessableEntity},
		{"program", "setup.exe", []byte("MZ.....program"), http.StatusUnprocessableEntity},
		{"page that runs in a browser", "page.html", []byte("<script>alert(1)</script>"), http.StatusUnprocessableEntity},
		{"image with script inside", "logo.svg", []byte("<svg onload='alert(1)'/>"), http.StatusUnprocessableEntity},
		{"program renamed to image", "photo.png", []byte("MZ.....program"), http.StatusUnprocessableEntity},
		{"text renamed to pdf", "report.pdf", []byte("just some text"), http.StatusUnprocessableEntity},
		{"no extension", "README", []byte("hello"), http.StatusUnprocessableEntity},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			expectStatus(t, app.upload(f.member, task.ID, c.file, c.content), c.status)
		})
	}
	if app.filesOnDisk() != 0 {
		t.Errorf("a refused file was stored: %d", app.filesOnDisk())
	}

	// A plain text file is fine.
	expectStatus(t, app.upload(f.member, task.ID, "notes.txt", []byte("hello")), http.StatusCreated)
}

func TestUploadSizeLimitFollowsThePlatformSetting(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)
	task := app.createTask(f.manager, f.project.ID, nil)
	root := app.firstSuperAdmin()
	expectStatus(t, app.send("PUT", "/api/v1/platform/settings", root,
		map[string]any{"supportEmail": "help@example.test", "maxUploadMb": 1, "sessionHours": 8}), http.StatusOK)

	big := bytes.Repeat([]byte("a"), 1<<20+1)
	expectStatus(t, app.upload(f.member, task.ID, "big.txt", big), http.StatusRequestEntityTooLarge)
	expectStatus(t, app.upload(f.member, task.ID, "ok.txt", big[:1<<20]), http.StatusCreated)
	// A file far over the limit is stopped while it is read.
	expectStatus(t, app.upload(f.member, task.ID, "huge.txt", bytes.Repeat([]byte("a"), 3<<20)), http.StatusRequestEntityTooLarge)
	if app.filesOnDisk() != 1 {
		t.Errorf("files on disk = %d, want only the allowed one", app.filesOnDisk())
	}
}

func TestUploadNeedsThePermissionAndDeleteNeedsARole(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)
	task := app.createTask(f.manager, f.project.ID, nil)
	file := decode[dto.AttachmentResponse](t, app.upload(f.manager, task.ID, "a.png", pngBytes))
	one := "/api/v1/attachments/" + file.ID.String()

	// A member who did not upload it may not delete it.
	expectStatus(t, app.do("DELETE", one, f.member, ""), http.StatusForbidden)

	app.setPermissions(app.adminToken("acme"), "team_member", []string{"comment.create"})
	expectStatus(t, app.upload(f.member, task.ID, "b.png", pngBytes), http.StatusForbidden)

	// The manager deletes it, and the file leaves the disk too.
	expectStatus(t, app.do("DELETE", one, f.manager, ""), http.StatusNoContent)
	if app.filesOnDisk() != 0 {
		t.Error("the file is still on disk")
	}
}

func TestDeletingATaskOrProjectRemovesItsFilesAndComments(t *testing.T) {
	app := newTestApp(t)
	f := newTaskFixture(app)
	first := app.createTask(f.manager, f.project.ID, nil)
	second := app.createTask(f.manager, f.project.ID, nil)
	for _, task := range []dto.TaskResponse{first, second} {
		expectStatus(t, app.upload(f.manager, task.ID, "a.png", pngBytes), http.StatusCreated)
		expectStatus(t, app.send("POST", app.taskPath(task.ID)+"/comments", f.manager, map[string]any{"body": "Hi"}), http.StatusCreated)
	}

	expectStatus(t, app.do("DELETE", app.taskPath(first.ID), f.manager, ""), http.StatusNoContent)
	if app.filesOnDisk() != 1 || app.client.Comment.Query().CountX(t.Context()) != 1 {
		t.Errorf("after the task: files %d, comments %d", app.filesOnDisk(), app.client.Comment.Query().CountX(t.Context()))
	}

	expectStatus(t, app.do("DELETE", app.projectPath(f.project.ID), app.adminToken("acme"), ""), http.StatusNoContent)
	if app.filesOnDisk() != 0 || app.client.Attachment.Query().CountX(t.Context()) != 0 {
		t.Errorf("after the project: files %d", app.filesOnDisk())
	}
}
