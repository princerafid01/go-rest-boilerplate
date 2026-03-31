package example

import "boilerplate/domain"

// Service is the contract the handler requires.
// The feature-level service (example/port.go) embeds this.
type Service interface {
	Create(domain.Example) (*domain.Example, error)
	Get(id int64, userID int64) (*domain.Example, error)
	List(userID int64, page, limit int64) ([]*domain.Example, error)
	Count(userID int64) (int64, error)
	Update(domain.Example) (*domain.Example, error)
	Delete(id int64, userID int64) error
}
