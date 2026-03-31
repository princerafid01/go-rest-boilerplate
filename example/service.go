package example

import "boilerplate/domain"

type service struct {
	repo ExampleRepo
}

func NewService(repo ExampleRepo) Service {
	return &service{repo: repo}
}

func (s *service) Create(e domain.Example) (*domain.Example, error) {
	return s.repo.Create(e)
}

func (s *service) Get(id int64, userID int64) (*domain.Example, error) {
	return s.repo.Get(id, userID)
}

func (s *service) List(userID int64, page, limit int64) ([]*domain.Example, error) {
	return s.repo.List(userID, page, limit)
}

func (s *service) Count(userID int64) (int64, error) {
	return s.repo.Count(userID)
}

func (s *service) Update(e domain.Example) (*domain.Example, error) {
	return s.repo.Update(e)
}

func (s *service) Delete(id int64, userID int64) error {
	return s.repo.Delete(id, userID)
}
