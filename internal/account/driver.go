package account

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"go.vel.build/velocity/auth"
	authsession "go.vel.build/velocity/auth/session"
	"go.vel.build/velocity/db"
	"go.vel.build/velocity/session"

	"example.com/velocity-app/internal/users"
)

// numberKey is the session key of the user's session number at sign in.
const numberKey = "session_number"

// driver is the auth driver of the pages: the session's user, while the
// session holds their current number. Signing out raises the number, so a
// copy of the cookie stops working too.
type driver struct {
	users *users.Store
}

// Driver returns the auth driver for auth.Middleware, which runs it once a
// request; auth.User, auth.RequireLogin and the handlers all go by it.
func Driver(store *users.Store) auth.Driver { return driver{users: store} }

// Challenge returns the session driver's challenge.
func (driver) Challenge() string { return authsession.Driver.Challenge() }

// Authenticate returns the user ID Identify finds.
func (d driver) Authenticate(r *http.Request) (string, error) {
	id, err := d.Identify(r)

	return id.User, err
}

// Identify returns the session's user, with the users.User as its detail. A
// user who is gone and an ended session are auth.ErrNoUser; a database that
// cannot be read fails the request.
func (d driver) Identify(r *http.Request) (auth.Identity, error) {
	// Read who the session says it is.
	key, err := authsession.Driver.Authenticate(r)
	if err != nil {
		return auth.Identity{}, err
	}

	// Find the user.
	u, err := d.users.ByKey(r.Context(), key)
	if errors.Is(err, db.ErrNotFound) {
		return auth.Identity{}, fmt.Errorf("account: the session's user is gone: %w", auth.ErrNoUser)
	}

	if err != nil {
		return auth.Identity{}, err
	}

	// Refuse a session from before the user's last sign out.
	if n, _ := session.From(r).Get(numberKey); n != strconv.FormatInt(u.SessionNumber, 10) {
		return auth.Identity{}, fmt.Errorf("account: the session was signed out: %w", auth.ErrNoUser)
	}

	return auth.Identity{User: key, Caller: auth.Caller{Kind: auth.KindUser, ID: key, Via: "session"}, Detail: u}, nil
}

// current returns the signed-in user the driver found.
func current(r *http.Request) (users.User, bool) {
	u, ok := auth.Detail(r).(users.User)

	return u, ok
}
