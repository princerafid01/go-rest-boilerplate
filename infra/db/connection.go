package db

import (
	"boilerplate/config"
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func GetConnectionString(cnf *config.DBConfig) string {
	conn := fmt.Sprintf(
		"user=%s password=%s host=%s port=%d dbname=%s",
		cnf.User, cnf.Password, cnf.Host, cnf.Port, cnf.Name,
	)
	if !cnf.EnableSSLMODE {
		conn += " sslmode=disable"
	}
	return conn
}

func NewConnection(cnf *config.DBConfig) (*sqlx.DB, error) {
	db, err := sqlx.Connect("postgres", GetConnectionString(cnf))
	if err != nil {
		return nil, fmt.Errorf("db connection error: %w", err)
	}
	return db, nil
}
