package users

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestMux() (*Handler, *http.ServeMux) {
	h := NewHandler(NewStore())
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", h.List)
	mux.HandleFunc("POST /users", h.Create)
	mux.HandleFunc("PUT /users/{id}", h.Update)
	return h, mux
}

func do(mux *http.ServeMux, method, target, body string) *httptest.ResponseRecorder {
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, r)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestHandler_Create_Success(t *testing.T) {
	_, mux := newTestMux()

	rec := do(mux, "POST", "/users", `{"name":"alice"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("got status %d, want 201", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("got Content-Type %q, want application/json", ct)
	}

	var got User
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if got.Name != "alice" || got.ID == "" {
		t.Errorf("got %+v, want non-empty ID and name=alice", got)
	}
}

func TestHandler_Create_BadInput(t *testing.T) {
	_, mux := newTestMux()

	cases := []struct{ name, body string }{
		{"invalid JSON", `{not json`},
		{"empty name", `{"name":""}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(mux, "POST", "/users", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("got status %d, want 400", rec.Code)
			}
		})
	}
}

func TestHandler_List(t *testing.T) {
	h, mux := newTestMux()
	h.store.Create("alice")
	h.store.Create("bob")

	rec := do(mux, "GET", "/users", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}

	var got []User
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("got %d users, want 2", len(got))
	}
}

func TestHandler_Update_Success(t *testing.T) {
	h, mux := newTestMux()
	created := h.store.Create("alice")

	rec := do(mux, "PUT", "/users/"+created.ID, `{"name":"alicia"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want 200", rec.Code)
	}

	var got User
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if got.Name != "alicia" || got.ID != created.ID {
		t.Errorf("got %+v, want id=%s name=alicia", got, created.ID)
	}
}

func TestHandler_Update_NotFound(t *testing.T) {
	_, mux := newTestMux()

	rec := do(mux, "PUT", "/users/missing", `{"name":"x"}`)
	if rec.Code != http.StatusNotFound {
		t.Errorf("got status %d, want 404", rec.Code)
	}
}
