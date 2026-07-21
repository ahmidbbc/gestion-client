package service

import (
	"errors"
	"testing"
)

type stubRepo struct {
	clients []Client
	err     error

	byIDErr   error
	created   *Client
	updated   *Client
	deletedID *int
}

func (r stubRepo) Ping() error                   { return nil }
func (r stubRepo) AllClients() ([]Client, error) { return r.clients, r.err }

func (r stubRepo) ClientByID(int) (Client, error) { return Client{}, r.byIDErr }
func (r *stubRepo) CreateClient(c Client) (Client, error) {
	if r.err != nil {
		return Client{}, r.err
	}
	stored := c
	r.created = &stored
	c.ID = 42
	return c, nil
}
func (r *stubRepo) UpdateClient(c Client) (Client, error) {
	if r.err != nil {
		return Client{}, r.err
	}
	stored := c
	r.updated = &stored
	return c, nil
}
func (r *stubRepo) DeleteClient(id int) error {
	if r.err != nil {
		return r.err
	}
	r.deletedID = &id
	return nil
}

func TestSearchClientsByName(t *testing.T) {
	repo := &stubRepo{clients: []Client{
		{ID: 1, Name: "Alice Martin"},
		{ID: 2, Name: "Bob Dupont"},
		{ID: 3, Name: "Charlie Durand"},
	}}
	svc := New(repo)

	cases := []struct {
		name  string
		query string
		want  []int
	}{
		{"case insensitive", "alice", []int{1}},
		{"partial match", "du", []int{2, 3}},
		{"trims whitespace", "  bob  ", []int{2}},
		{"empty returns all", "", []int{1, 2, 3}},
		{"no match", "zoe", []int{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := svc.SearchClientsByName(tc.query)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %d results, want %d: %v", len(got), len(tc.want), got)
			}
			for i, id := range tc.want {
				if got[i].ID != id {
					t.Errorf("result %d: got ID %d, want %d", i, got[i].ID, id)
				}
			}
		})
	}
}

func TestAddClient(t *testing.T) {
	t.Run("valid client is persisted with trimmed fields", func(t *testing.T) {
		repo := &stubRepo{}
		svc := New(repo)

		got, err := svc.AddClient(Client{
			ID:    99,
			Name:  "  Dana Petit  ",
			Email: "  dana@example.com ",
			Phone: " 0605060708 ",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.ID != 42 {
			t.Errorf("got ID %d, want repository-assigned 42", got.ID)
		}
		if repo.created == nil {
			t.Fatal("expected client to be persisted")
		}
		if repo.created.Name != "Dana Petit" || repo.created.Email != "dana@example.com" || repo.created.Phone != "0605060708" {
			t.Errorf("fields not trimmed before storage: %+v", *repo.created)
		}
		if repo.created.ID != 0 {
			t.Errorf("caller-supplied ID should be reset before create, got %d", repo.created.ID)
		}
	})

	t.Run("phone is optional", func(t *testing.T) {
		repo := &stubRepo{}
		svc := New(repo)
		if _, err := svc.AddClient(Client{Name: "No Phone", Email: "np@example.com"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	cases := []struct {
		name    string
		client  Client
		wantErr error
	}{
		{"missing name", Client{Email: "a@b.co"}, ErrNameRequired},
		{"missing email", Client{Name: "X"}, ErrEmailRequired},
		{"invalid email", Client{Name: "X", Email: "not-an-email"}, ErrEmailInvalid},
		{"invalid phone", Client{Name: "X", Email: "a@b.co", Phone: "abc"}, ErrPhoneInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &stubRepo{}
			svc := New(repo)
			_, err := svc.AddClient(tc.client)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error %v, want %v", err, tc.wantErr)
			}
			if repo.created != nil {
				t.Error("invalid client should not be persisted")
			}
		})
	}
}

func TestEditClient(t *testing.T) {
	t.Run("existing client is updated with trimmed fields", func(t *testing.T) {
		repo := &stubRepo{}
		svc := New(repo)

		got, err := svc.EditClient(Client{
			ID:    5,
			Name:  "  Eve Renard  ",
			Email: " eve@example.com ",
			Phone: " 0611223344 ",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.ID != 5 {
			t.Errorf("got ID %d, want 5", got.ID)
		}
		if repo.updated == nil {
			t.Fatal("expected client to be updated")
		}
		if repo.updated.Name != "Eve Renard" || repo.updated.Email != "eve@example.com" || repo.updated.Phone != "0611223344" {
			t.Errorf("fields not trimmed before storage: %+v", *repo.updated)
		}
	})

	t.Run("missing client returns ErrClientNotFound", func(t *testing.T) {
		repo := &stubRepo{byIDErr: errors.New("not found")}
		svc := New(repo)

		_, err := svc.EditClient(Client{ID: 99, Name: "X", Email: "a@b.co"})
		if !errors.Is(err, ErrClientNotFound) {
			t.Fatalf("got error %v, want ErrClientNotFound", err)
		}
		if repo.updated != nil {
			t.Error("missing client should not trigger an update")
		}
	})

	cases := []struct {
		name    string
		client  Client
		wantErr error
	}{
		{"missing name", Client{ID: 1, Email: "a@b.co"}, ErrNameRequired},
		{"missing email", Client{ID: 1, Name: "X"}, ErrEmailRequired},
		{"invalid email", Client{ID: 1, Name: "X", Email: "nope"}, ErrEmailInvalid},
		{"invalid phone", Client{ID: 1, Name: "X", Email: "a@b.co", Phone: "abc"}, ErrPhoneInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &stubRepo{}
			svc := New(repo)
			_, err := svc.EditClient(tc.client)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error %v, want %v", err, tc.wantErr)
			}
			if repo.updated != nil {
				t.Error("invalid client should not be persisted")
			}
		})
	}
}

func TestDeleteClient(t *testing.T) {
	t.Run("existing client is deleted", func(t *testing.T) {
		repo := &stubRepo{}
		svc := New(repo)

		if err := svc.DeleteClient(7); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.deletedID == nil || *repo.deletedID != 7 {
			t.Errorf("expected client 7 to be deleted, got %v", repo.deletedID)
		}
	})

	t.Run("missing client returns ErrClientNotFound", func(t *testing.T) {
		repo := &stubRepo{byIDErr: errors.New("not found")}
		svc := New(repo)

		err := svc.DeleteClient(99)
		if !errors.Is(err, ErrClientNotFound) {
			t.Fatalf("got error %v, want ErrClientNotFound", err)
		}
		if repo.deletedID != nil {
			t.Error("missing client should not trigger a delete")
		}
	})
}
