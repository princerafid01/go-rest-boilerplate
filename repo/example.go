package repo

import (
	"boilerplate/domain"
	"boilerplate/example"
	"database/sql"

	"github.com/jmoiron/sqlx"
)

type ExampleRepo interface {
	example.ExampleRepo
}

type exampleRepo struct {
	db *sqlx.DB
}

func NewExampleRepo(db *sqlx.DB) ExampleRepo {
	return &exampleRepo{db: db}
}

func (r *exampleRepo) Create(e domain.Example) (*domain.Example, error) {
	query := `
		INSERT INTO examples (user_id, name)
		VALUES (:user_id, :name)
		RETURNING id, created_at, updated_at
	`
	rows, err := r.db.NamedQuery(query, e)
	if err != nil {
		return nil, err
	}
	if rows.Next() {
		if err = rows.Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}
	}
	return &e, nil
}

func (r *exampleRepo) Get(id int64, userID int64) (*domain.Example, error) {
	var e domain.Example
	query := `
		SELECT id, user_id, name, created_at, updated_at
		FROM examples
		WHERE id = $1 AND user_id = $2
	`
	if err := r.db.Get(&e, query, id, userID); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &e, nil
}

func (r *exampleRepo) List(userID int64, page, limit int64) ([]*domain.Example, error) {
	var list []*domain.Example
	offset := (page - 1) * limit
	query := `
		SELECT id, user_id, name, created_at, updated_at
		FROM examples
		WHERE user_id = $1
		ORDER BY id
		LIMIT $2 OFFSET $3
	`
	if err := r.db.Select(&list, query, userID, limit, offset); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return list, nil
}

func (r *exampleRepo) Count(userID int64) (int64, error) {
	var count int64
	query := `SELECT COUNT(*) FROM examples WHERE user_id = $1`
	if err := r.db.Get(&count, query, userID); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *exampleRepo) Update(e domain.Example) (*domain.Example, error) {
	query := `
		UPDATE examples
		SET name = :name, updated_at = NOW()
		WHERE id = :id AND user_id = :user_id
		RETURNING updated_at
	`
	rows, err := r.db.NamedQuery(query, e)
	if err != nil {
		return nil, err
	}
	if rows.Next() {
		if err = rows.Scan(&e.UpdatedAt); err != nil {
			return nil, err
		}
	}
	return &e, nil
}

func (r *exampleRepo) Delete(id int64, userID int64) error {
	query := `DELETE FROM examples WHERE id = $1 AND user_id = $2`
	_, err := r.db.Exec(query, id, userID)
	return err
}
