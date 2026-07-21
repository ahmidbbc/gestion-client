package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gestion-client/internal/service"
)

// fakeRepo is an in-memory Repository used to drive the handlers through the
// real service layer.
type fakeRepo struct {
	clients map[int]service.Client
	nextID  int
}

func newFakeRepo(seed ...service.Client) *fakeRepo {
	r := &fakeRepo{clients: map[int]service.Client{}, nextID: 1}
	for _, c := range seed {
		r.clients[c.ID] = c
		if c.ID >= r.nextID {
			r.nextID = c.ID + 1
		}
	}
	return r
}

func (r *fakeRepo) Ping() error { return nil }

func (r *fakeRepo) AllClients() ([]service.Client, error) {
	out := make([]service.Client, 0, len(r.clients))
	for _, c := range r.clients {
		out = append(out, c)
	}
	return out, nil
}

func (r *fakeRepo) ClientByID(id int) (service.Client, error) {
	c, ok := r.clients[id]
	if !ok {
		return service.Client{}, service.ErrClientNotFound
	}
	return c, nil
}

func (r *fakeRepo) CreateClient(c service.Client) (service.Client, error) {
	c.ID = r.nextID
	r.nextID++
	r.clients[c.ID] = c
	return c, nil
}

func (r *fakeRepo) UpdateClient(c service.Client) (service.Client, error) {
	r.clients[c.ID] = c
	return c, nil
}

func (r *fakeRepo) DeleteClient(id int) error {
	delete(r.clients, id)
	return nil
}

func newTestServer(repo service.Repository) http.Handler {
	return NewHandler(service.New(repo)).routes()
}

func TestCreateClient(t *testing.T) {
	t.Run("valid client returns 201 with assigned id", func(t *testing.T) {
		repo := newFakeRepo()
		srv := newTestServer(repo)

		body := `{"name":"Dana Petit","email":"dana@example.com","phone":"0605060708"}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/clients", strings.NewReader(body))
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("got status %d, want 201: %s", rec.Code, rec.Body)
		}
		var got service.Client
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if got.ID == 0 || got.Name != "Dana Petit" {
			t.Errorf("unexpected client: %+v", got)
		}
	})

	t.Run("invalid JSON returns 400", func(t *testing.T) {
		srv := newTestServer(newFakeRepo())
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/clients", strings.NewReader("{not json"))
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("got status %d, want 400", rec.Code)
		}
	})

	t.Run("validation failure returns 400", func(t *testing.T) {
		srv := newTestServer(newFakeRepo())
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/clients", strings.NewReader(`{"name":"","email":"x@y.co"}`))
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("got status %d, want 400", rec.Code)
		}
	})
}

func TestUpdateClient(t *testing.T) {
	seed := service.Client{ID: 1, Name: "Alice", Email: "alice@example.com"}

	t.Run("existing client returns 200", func(t *testing.T) {
		srv := newTestServer(newFakeRepo(seed))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/clients/1", strings.NewReader(`{"name":"Alice M","email":"alice.m@example.com"}`))
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("got status %d, want 200: %s", rec.Code, rec.Body)
		}
		var got service.Client
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if got.ID != 1 || got.Name != "Alice M" {
			t.Errorf("unexpected client: %+v", got)
		}
	})

	t.Run("missing client returns 404", func(t *testing.T) {
		srv := newTestServer(newFakeRepo(seed))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/clients/99", strings.NewReader(`{"name":"X","email":"x@y.co"}`))
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("got status %d, want 404", rec.Code)
		}
	})

	t.Run("non-numeric id returns 400", func(t *testing.T) {
		srv := newTestServer(newFakeRepo(seed))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/clients/abc", strings.NewReader(`{"name":"X","email":"x@y.co"}`))
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("got status %d, want 400", rec.Code)
		}
	})

	t.Run("validation failure returns 400", func(t *testing.T) {
		srv := newTestServer(newFakeRepo(seed))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/clients/1", strings.NewReader(`{"name":"X","email":"bad"}`))
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("got status %d, want 400", rec.Code)
		}
	})
}

func TestDeleteClient(t *testing.T) {
	seed := service.Client{ID: 1, Name: "Alice", Email: "alice@example.com"}

	t.Run("existing client returns 204", func(t *testing.T) {
		repo := newFakeRepo(seed)
		srv := newTestServer(repo)
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/clients/1", nil)
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("got status %d, want 204", rec.Code)
		}
		if _, ok := repo.clients[1]; ok {
			t.Error("client was not removed from the repository")
		}
	})

	t.Run("missing client returns 404", func(t *testing.T) {
		srv := newTestServer(newFakeRepo(seed))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/clients/99", nil)
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("got status %d, want 404", rec.Code)
		}
	})

	t.Run("non-numeric id returns 400", func(t *testing.T) {
		srv := newTestServer(newFakeRepo(seed))
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/clients/abc", nil)
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("got status %d, want 400", rec.Code)
		}
	})
}
