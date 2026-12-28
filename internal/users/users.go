// Package users keeps the app's users and checks their passwords.
package users

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.vel.build/velocity/db"
	"go.vel.build/velocity/hash"
)

// ErrEmailTaken means another user has the email.
var ErrEmailTaken = errors.New("users: email taken")

// ErrCredentials means the email and password match no user.
var ErrCredentials = errors.New("users: credentials do not match")

// User is a user as pages show it; the password hash and the session number
// stay out.
type User struct {
	ID    int64  `db:"id" json:"id"`
	Name  string `db:"name" json:"name"`
	Email string `db:"email" json:"email"`
	// SessionNumber is the number a session must hold to be the user's.
	SessionNumber int64 `db:"session_number" json:"-"`
}

// row is a user as the table holds it.
type row struct {
	User
	Hash string `db:"password_hash"`
}

// Store reads and writes the users table.
type Store struct {
	db     *db.DB
	hasher *hash.Hasher
}

// New returns a store on d that hashes passwords with hasher.
func New(d *db.DB, hasher *hash.Hasher) *Store {
	return &Store{db: d, hasher: hasher}
}

// Key returns the key the session keeps for u.
func Key(u User) string { return strconv.FormatInt(u.ID, 10) }

// Create adds a user with a hash of password. A taken email fails with
// ErrEmailTaken.
func (s *Store) Create(ctx context.Context, name, email, password string) (User, error) {
	// Hash the password first: it is slow, and needs no transaction.
	stored, err := s.hasher.Make(password)
	if err != nil {
		return User{}, fmt.Errorf("users: hash: %w", err)
	}

	// Insert the user and read back its id.
	rows, err := db.Query[User](ctx, s.db, `INSERT INTO users (name, email, password_hash, created_at) VALUES ($1, $2, $3, $4) RETURNING id, name, email, session_number`,
		strings.TrimSpace(name), normal(email), stored, time.Now())
	switch {
	case errors.Is(err, db.ErrUnique):
		return User{}, ErrEmailTaken
	case err != nil:
		return User{}, fmt.Errorf("users: create: %w", err)
	}

	return rows[0], nil
}

// Authenticate returns the user with email when password matches. A wrong
// password and an unknown email both fail with ErrCredentials, in about the
// same time.
func (s *Store) Authenticate(ctx context.Context, email, password string) (User, error) {
	// Find the user; an unknown email checks against an empty hash, so it
	// takes as long as a wrong password.
	rows, err := db.Query[row](ctx, s.db, `SELECT id, name, email, session_number, password_hash FROM users WHERE email = $1`, normal(email))
	if err != nil {
		return User{}, fmt.Errorf("users: find: %w", err)
	}

	var found row
	if len(rows) == 1 {
		found = rows[0]
	}

	// Check the password; any failure is a failed sign in.
	if err := s.hasher.Check(password, found.Hash); err != nil || len(rows) != 1 {
		return User{}, ErrCredentials
	}

	return found.User, nil
}

// ByKey returns the user the session key names, or db.ErrNotFound.
func (s *Store) ByKey(ctx context.Context, key string) (User, error) {
	id, err := strconv.ParseInt(key, 10, 64)
	if err != nil {
		return User{}, db.ErrNotFound
	}

	rows, err := db.Query[User](ctx, s.db, `SELECT id, name, email, session_number FROM users WHERE id = $1`, id)
	switch {
	case err != nil:
		return User{}, fmt.Errorf("users: find: %w", err)
	case len(rows) == 0:
		return User{}, db.ErrNotFound
	}

	return rows[0], nil
}

// EndSessions ends every session of the user with id: it raises their
// session number, in one atomic update.
func (s *Store) EndSessions(ctx context.Context, id int64) error {
	if _, err := db.Exec(ctx, s.db, `UPDATE users SET session_number = session_number + 1 WHERE id = $1`, id); err != nil {
		return fmt.Errorf("users: end sessions: %w", err)
	}

	return nil
}

// normal returns email trimmed and in lower case, as the table keeps it.
func normal(email string) string { return strings.ToLower(strings.TrimSpace(email)) }
