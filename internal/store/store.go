// Package store is a repository: data access only, ZERO business logic.
package store

import "gestion-client/internal/service"

// Store is the concrete repository implementation. It holds clients in memory.
type Store struct {
	clients []service.Client
}

// New builds a Store seeded with sample clients.
func New() *Store {
	return &Store{
		clients: []service.Client{
			{ID: 1, Name: "Alice Martin", Email: "alice.martin@example.com", Phone: "0601020304"},
			{ID: 2, Name: "Bob Dupont", Email: "bob.dupont@example.com", Phone: "0602030405"},
			{ID: 3, Name: "Charlie Durand", Email: "charlie.durand@example.com", Phone: "0603040506"},
		},
	}
}

// Ping reports repository readiness.
func (s *Store) Ping() error {
	return nil
}

// AllClients returns every stored client.
func (s *Store) AllClients() ([]service.Client, error) {
	return s.clients, nil
}
