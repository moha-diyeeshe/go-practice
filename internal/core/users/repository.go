// package users

// import (
// 	"context"
// 	"fmt"
// 	"github.com/jackc/pgx/v5"         // Uses pgx.ErrNoRows sentinel for "record missing" checks.
// 	"github.com/jackc/pgx/v5/pgconn"  // Uses pgconn.PgError to inspect Postgres error codes.
// 	"github.com/jackc/pgx/v5/pgxpool" // Uses pgxpool.Pool as shared Postgres connection pool.
// 	"time"
// 	"errors"


// )

// var ErrorUserNotFound = errors.New("user not found")

// type Repository struct {
// 	pool *pgxpool.Pool
// }


// func NewRepository(pool *pgxpool.Pool) *Repository {
// 	return &Repository{pool: pool}
// }


// func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
// 	query := `CREATE TABLE IF NOT EXISTS users (
// 		id SERIAL PRIMARY KEY,
// 		username VARCHAR(50) NOT NULL,
// 		phone VARCHAR(20) NOT NULL,
// 		email VARCHAR(100) NOT NULL UNIQUE,
// 		password VARCHAR(255) NOT NULL,
// 		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
// 		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
// 	);`
// 	_err := r.pool.Exec(ctx, query)
// 	if _err != nil {
// 		return nil, fmt.Errorf("failed to create users table: %w", _err)
// 	}

// 	return nil, nil
// }

// func (r *Repository) CreateUser(ctx context.Context, user *User) (*User, error) {
// 	query := `INSERT INTO users (username, phone, email, password) VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at`
// 	var u User
// 	err := r.pool.QueryRow(ctx, query, user.Username, user.Phone, user.Email, user.Password).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)


// 	if err != nil {
// 		var pgErr *pgconn.PgError
// 		if errors.As(err, &pgErr) {
// 			if pgErr.Code == "23505" { // Unique violation
// 				return nil, fmt.Errorf("email already exists: %w", err)
// 			}
// 		}
// 		return nil, fmt.Errorf("failed to create user: %w", err)
// 	}
// 	return &u, nil
// }