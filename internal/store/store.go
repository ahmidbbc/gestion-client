// Package store is a repository: data access only, ZERO business logic.
package store

import (
	"errors"

	"gestion-client/internal/service"
)

// ErrNotFound is returned when no client matches the requested ID.
var ErrNotFound = errors.New("client not found")

// Store is the concrete repository implementation. It holds clients in memory.
type Store struct {
	clients []service.Client
	nextID  int
}

// New builds a Store seeded with sample clients.
func New() *Store {
	return &Store{
		clients: []service.Client{
			{ID: 1, Name: "Alice Martin", Email: "alice.martin@example.com", Phone: "0601020304"},
			{ID: 2, Name: "Bob Dupont", Email: "bob.dupont@example.com", Phone: "0602030405"},
			{ID: 3, Name: "Charlie Durand", Email: "charlie.durand@example.com", Phone: "0603040506"},
		},
		nextID: 4,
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

// ClientByID returns the client with the given ID, or ErrNotFound.
func (s *Store) ClientByID(id int) (service.Client, error) {
	for _, c := range s.clients {
		if c.ID == id {
			return c, nil
		}
	}
	return service.Client{}, ErrNotFound
}

// CreateClient stores a new client, assigning it a fresh ID, and returns it.
func (s *Store) CreateClient(c service.Client) (service.Client, error) {
	c.ID = s.nextID
	s.nextID++
	s.clients = append(s.clients, c)
	return c, nil
}

// UpdateClient replaces the client sharing c.ID, or returns ErrNotFound.
func (s *Store) UpdateClient(c service.Client) (service.Client, error) {
	for i := range s.clients {
		if s.clients[i].ID == c.ID {
			s.clients[i] = c
			return c, nil
		}
	}
	return service.Client{}, ErrNotFound
}

// DeleteClient removes the client with the given ID, or returns ErrNotFound.
func (s *Store) DeleteClient(id int) error {
	for i := range s.clients {
		if s.clients[i].ID == id {
			s.clients = append(s.clients[:i], s.clients[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}
