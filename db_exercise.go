package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID
	Email     string
	CreatedAt time.Time
	Active    bool
}

type DataStore interface {
	GetUser(ctx context.Context, id int) (*User, error)
	CreateUser(ctx context.Context, email string) (*User, error)
	GetActiveUsers(ctx context.Context) ([]User, error)
	DeactivateOldUsers(ctx context.Context, before time.Time) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

type dataStore struct {
	db *sql.DB
}

func NewDataStore(ctx context.Context, driver, ds string) (DataStore, error) {
	db, err := sql.Open(driver, ds)
	if err != nil {
		return nil, err
	}
	err = db.PingContext(ctx)
	if err != nil {
		return nil, err
	}
	db.SetMaxIdleConns(25)
	db.SetMaxOpenConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	return &dataStore{
		db: db,
	}, nil
}

func (ds dataStore) GetUser(ctx context.Context, id int) (*User, error) {
	row := ds.db.QueryRowContext(ctx, "SELECT id, email, created_at FROM users WHERE id = ?", id)
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (ds dataStore) CreateUser(ctx context.Context, email string) (*User, error) {
	user := &User{
		ID:        uuid.New(),
		Email:     email,
		CreatedAt: time.Now(),
	}
	_, err := ds.db.ExecContext(ctx, "INSERT INTO users (id, email, created_at) VALUES (?, ?, ?)", user.ID, user.Email, user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (ds dataStore) GetActiveUsers(ctx context.Context) ([]User, error) {
	rows, err := ds.db.QueryContext(ctx, "SELECT id, email, created_at FROM users WHERE active = True")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		err := rows.Scan(&u.ID, &u.Email, &u.CreatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

func (ds dataStore) DeactivateOldUsers(ctx context.Context, before time.Time) error {
	res, err := ds.db.ExecContext(ctx, "UPDATE users SET active = False WHERE created_at < ?", before)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	log.Printf("%d users have beed deactivated", rows)
	return nil
}

func (ds dataStore) DeleteUser(ctx context.Context, id uuid.UUID) error {
	_, err := ds.db.ExecContext(ctx, "DELETE FROM users WHERE id = ?", id)
	return err
}
