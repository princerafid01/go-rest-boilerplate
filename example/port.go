package example

import (
	"boilerplate/domain"
	exampleHandler "boilerplate/rest/handlers/example"
)

// Service lists what this package exposes to its consumers.
// It embeds the handler-level Service so the interface stays in sync automatically.
type Service interface {
	exampleHandler.Service
}

// ExampleRepo lists what this package depends on from the data layer.
type ExampleRepo interface {
	Create(e domain.Example) (*domain.Example, error)
	Get(id int64, userID int64) (*domain.Example, error)
	List(userID int64, page, limit int64) ([]*domain.Example, error)
	Count(userID int64) (int64, error)
	Update(e domain.Example) (*domain.Example, error)
	Delete(id int64, userID int64) error
}
