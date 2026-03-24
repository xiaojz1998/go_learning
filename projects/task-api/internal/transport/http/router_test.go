package httptransport

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xiaojz1998/go_learning/projects/task-api/internal/repository/filetask"
	"github.com/xiaojz1998/go_learning/projects/task-api/internal/service"
)

func newTestServer(t *testing.T) http.Handler {
	t.Helper()

	repo, err := filetask.New(t.TempDir() + "/tasks.json")
	if err != nil {
		t.Fatalf("filetask.New() error = %v", err)
	}

	svc := service.NewTaskService(repo)
	handler := NewHandler(svc)
	return NewRouter(log.New(io.Discard, "", 0), handler)
}

func TestTaskLifecycle(t *testing.T) {
	server := newTestServer(t)

	body, _ := json.Marshal(map[string]any{
		"title":       "learn go",
		"description": "practice http and repository layers",
	})

	createReq := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewReader(body))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	server.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", createRec.Code, createRec.Body.String())
	}

	var created struct {
		OK   bool `json:"ok"`
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal create response: %v", err)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	listRec := httptest.NewRecorder()
	server.ServeHTTP(listRec, listReq)

	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d", listRec.Code)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/tasks/"+created.Data.ID, nil)
	getRec := httptest.NewRecorder()
	server.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("get status = %d", getRec.Code)
	}

	updateBody, _ := json.Marshal(map[string]any{
		"title":       "learn go deeply",
		"description": "practice more",
		"status":      "done",
	})
	updateReq := httptest.NewRequest(http.MethodPut, "/tasks/"+created.Data.ID, bytes.NewReader(updateBody))
	updateRec := httptest.NewRecorder()
	server.ServeHTTP(updateRec, updateReq)

	if updateRec.Code != http.StatusOK {
		t.Fatalf("update status = %d", updateRec.Code)
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/tasks/"+created.Data.ID, nil)
	deleteRec := httptest.NewRecorder()
	server.ServeHTTP(deleteRec, deleteReq)

	if deleteRec.Code != http.StatusOK {
		t.Fatalf("delete status = %d", deleteRec.Code)
	}
}
