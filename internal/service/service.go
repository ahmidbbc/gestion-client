// Package service holds usecases: business orchestration. It depends on
// repository interfaces, never on the api (handler) layer.
package service

import "strings"

// Client is the core domain entity.
type Client struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

// Repository is the data-access port the service depends on. The concrete
// implementation lives in internal/store.
type Repository interface {
	Ping() error
	AllClients() ([]Client, error)
	ClientByID(id int) (Client, error)
	CreateClient(c Client) (Client, error)
	UpdateClient(c Client) (Client, error)
	DeleteClient(id int) error
}

// ListClients returns every client.
func (s *Service) ListClients() ([]Client, error) {
	return s.repo.AllClients()
}

// Service orchestrates business logic over its repository dependencies.
type Service struct {
	repo Repository
}

// New builds a Service with its injected repository.
func New(repo Repository) *Service {
	return &Service{repo: repo}
}

// SearchClientsByName returns clients whose name contains the given query,
// matched case-insensitively. An empty query returns all clients.
func (s *Service) SearchClientsByName(query string) ([]Client, error) {
	clients, err := s.repo.AllClients()
	if err != nil {
		return nil, err
	}

	needle := strings.ToLower(strings.TrimSpace(query))
	if needle == "" {
		return clients, nil
	}

	matches := make([]Client, 0, len(clients))
	for _, c := range clients {
		if strings.Contains(strings.ToLower(c.Name), needle) {
			matches = append(matches, c)
		}
	}
	return matches, nil
}
