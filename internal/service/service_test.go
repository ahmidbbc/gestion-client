package service

import "testing"

type stubRepo struct {
	clients []Client
	err     error
}

func (r stubRepo) Ping() error                   { return nil }
func (r stubRepo) AllClients() ([]Client, error) { return r.clients, r.err }

func (r stubRepo) ClientByID(int) (Client, error)        { return Client{}, r.err }
func (r stubRepo) CreateClient(c Client) (Client, error) { return c, r.err }
func (r stubRepo) UpdateClient(c Client) (Client, error) { return c, r.err }
func (r stubRepo) DeleteClient(int) error                { return r.err }

func TestSearchClientsByName(t *testing.T) {
	repo := stubRepo{clients: []Client{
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
