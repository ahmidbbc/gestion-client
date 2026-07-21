// Package service holds usecases: business orchestration. It depends on
// repository interfaces, never on the api (handler) layer.
package service

import (
	"errors"
	"regexp"
	"strings"
)

// Validation errors returned by AddClient.
var (
	ErrNameRequired  = errors.New("name is required")
	ErrEmailRequired = errors.New("email is required")
	ErrEmailInvalid  = errors.New("email is invalid")
	ErrPhoneInvalid  = errors.New("phone is invalid")
)

// ErrClientNotFound is returned when an operation targets a client that does
// not exist.
var ErrClientNotFound = errors.New("client not found")

var (
	emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	phonePattern = regexp.MustCompile(`^\+?[0-9 ]{6,20}$`)
)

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

// AddClient validates the supplied fields and persists a new client. Name and
// email are mandatory; email and (when present) phone must be well-formed. The
// input is trimmed before storage and the persisted client (with its assigned
// ID) is returned.
func (s *Service) AddClient(c Client) (Client, error) {
	c, err := validateClient(c)
	if err != nil {
		return Client{}, err
	}

	c.ID = 0
	return s.repo.CreateClient(c)
}

// EditClient verifies the client exists, validates the supplied fields, and
// persists the update. It returns ErrClientNotFound when no client has c.ID,
// or a validation error when the fields are invalid.
func (s *Service) EditClient(c Client) (Client, error) {
	if _, err := s.repo.ClientByID(c.ID); err != nil {
		return Client{}, ErrClientNotFound
	}

	c, err := validateClient(c)
	if err != nil {
		return Client{}, err
	}

	return s.repo.UpdateClient(c)
}

// validateClient trims the client's fields and enforces the domain rules: name
// and email are mandatory, email must be well-formed, and phone (when present)
// must be well-formed. The trimmed client is returned on success.
func validateClient(c Client) (Client, error) {
	c.Name = strings.TrimSpace(c.Name)
	c.Email = strings.TrimSpace(c.Email)
	c.Phone = strings.TrimSpace(c.Phone)

	if c.Name == "" {
		return Client{}, ErrNameRequired
	}
	if c.Email == "" {
		return Client{}, ErrEmailRequired
	}
	if !emailPattern.MatchString(c.Email) {
		return Client{}, ErrEmailInvalid
	}
	if c.Phone != "" && !phonePattern.MatchString(c.Phone) {
		return Client{}, ErrPhoneInvalid
	}

	return c, nil
}

// DeleteClient verifies the client exists, then removes it via the repository.
// It returns ErrClientNotFound when no client has the given ID.
func (s *Service) DeleteClient(id int) error {
	if _, err := s.repo.ClientByID(id); err != nil {
		return ErrClientNotFound
	}
	return s.repo.DeleteClient(id)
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
