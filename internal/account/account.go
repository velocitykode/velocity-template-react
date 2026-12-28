// Package account signs users up, in and out, and shows the dashboard.
package account

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.vel.build/velocity/auth"
	"go.vel.build/velocity/cache"
	"go.vel.build/velocity/page"
	"go.vel.build/velocity/problem"
	"go.vel.build/velocity/session"
	"go.vel.build/velocity/validate"

	"example.com/velocity-app/internal/users"
)

// Handlers serve the account routes.
type Handlers struct {
	pages *page.Engine
	users *users.Store
	// failures counts sign in attempts per email.
	failures *cache.Space
}

// The most sign in attempts for one email, from any client, in a window
// without one that works; past it the email is refused until the window
// ends.
const (
	maxFailures   = 10
	failureWindow = 15 * time.Minute
)

// errLocked is the error for a sign in to an email past maxFailures.
var errLocked = problem.New(problem.TooManyRequests, "login: too many failed sign ins for this email; try again later")

// New returns the account handlers over pages and store; failures counts
// sign in attempts per email.
func New(pages *page.Engine, store *users.Store, failures *cache.Space) *Handlers {
	return &Handlers{pages: pages, users: store, failures: failures}
}

// Props returns the props every page gets: the signed-in user, the flashed
// status, and the last form's errors and input.
func (h *Handlers) Props(r *http.Request) (page.Props, error) {
	s := session.From(r)
	if s == nil {
		return page.Props{}, nil
	}

	// Find the signed-in user, if any.
	var user any
	if u, ok := current(r); ok {
		user = u
	}

	status, _ := s.Flashed("status")

	return page.Props{
		"auth":   map[string]any{"user": user},
		"flash":  map[string]string{"status": status},
		"errors": s.Errors(),
		"old":    s.Old(),
	}, nil
}

// Home renders the welcome page, or sends a signed-in user to the dashboard.
func (h *Handlers) Home(w http.ResponseWriter, r *http.Request) error {
	if _, ok := current(r); ok {
		return h.pages.Redirect(w, r, "/dashboard")
	}

	return h.pages.Render(w, r, "Home", page.Props{})
}

// LoginPage renders the sign in form, or sends a signed-in user on.
func (h *Handlers) LoginPage(w http.ResponseWriter, r *http.Request) error {
	if _, ok := current(r); ok {
		return h.pages.Redirect(w, r, "/dashboard")
	}

	return h.pages.Render(w, r, "Auth/Login", page.Props{})
}

// RegisterPage renders the sign up form, or sends a signed-in user on.
func (h *Handlers) RegisterPage(w http.ResponseWriter, r *http.Request) error {
	if _, ok := current(r); ok {
		return h.pages.Redirect(w, r, "/dashboard")
	}

	return h.pages.Render(w, r, "Auth/Register", page.Props{})
}

// Dashboard renders the signed-in user's dashboard.
func (h *Handlers) Dashboard(w http.ResponseWriter, r *http.Request) error {
	return h.pages.Render(w, r, "Dashboard", page.Props{})
}

// registerInput is the body of POST /register.
type registerInput struct {
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

// Validate checks the new account.
func (in registerInput) Validate() error {
	var errs validate.Errors
	errs.Check("name", validate.Required(in.Name), validate.MaxLen(in.Name, 100))
	errs.Check("email", validate.Required(in.Email), validate.Email(in.Email), validate.MaxLen(in.Email, 254))
	errs.Check("password", validate.Required(in.Password), validate.MinLen(in.Password, 8), validate.MaxLen(in.Password, 200))
	if in.Password != in.PasswordConfirmation {
		errs.Add("password_confirmation", "The passwords do not match.")
	}

	return errs.Err()
}

// loginInput is the body of POST /login.
type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Validate checks the sign in form.
func (in loginInput) Validate() error {
	var errs validate.Errors
	errs.Check("email", validate.Required(in.Email), validate.Email(in.Email), validate.MaxLen(in.Email, 254))
	errs.Check("password", validate.Required(in.Password), validate.MaxLen(in.Password, 200))

	return errs.Err()
}

// Register creates the account, signs it in and sends it to the dashboard.
func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) error {
	// Read and check the form; a bad one goes back with its errors.
	var in registerInput
	old := func() map[string]string { return map[string]string{"name": in.Name, "email": in.Email} }
	if err := validate.JSON(w, r, &in); err != nil {
		return h.back(w, r, err, old(), "/register")
	}

	// Create the user; a taken email goes back as a field error.
	u, err := h.users.Create(r.Context(), in.Name, in.Email, in.Password)
	if errors.Is(err, users.ErrEmailTaken) {
		return h.back(w, r, field("email", "This email is taken."), old(), "/register")
	}

	if err != nil {
		return fmt.Errorf("register: %w", err)
	}

	return h.signIn(w, r, u, "Welcome, "+u.Name+".")
}

// Login signs the user in and sends them where they were going.
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) error {
	// Read and check the form; a bad one goes back with its errors.
	var in loginInput
	if err := validate.JSON(w, r, &in); err != nil {
		return h.back(w, r, err, map[string]string{"email": in.Email}, "/login")
	}

	// Count the attempt against the email, from any client, before the
	// password is checked, in one atomic add: past maxFailures in the window
	// it is refused, so parallel guesses cannot all slip through. A count
	// the cache cannot make refuses nothing; the route limits each client
	// too.
	key := "n-" + emailKey(in.Email)
	if n, err := h.failures.Count(r.Context(), key, failureWindow); err == nil && n > maxFailures {
		w.Header().Set("Retry-After", strconv.Itoa(int(failureWindow.Seconds())))
		return errLocked
	}

	// Check the password; a miss goes back without saying which part.
	u, err := h.users.Authenticate(r.Context(), in.Email, in.Password)
	if errors.Is(err, users.ErrCredentials) {
		return h.back(w, r, field("email", "These credentials do not match our records."), map[string]string{"email": in.Email}, "/login")
	}

	if err != nil {
		return fmt.Errorf("login: %w", err)
	}

	// A sign in that works clears the email's count, so only failures add
	// up.
	_ = h.failures.Delete(r.Context(), key)

	return h.signIn(w, r, u, "Signed in as "+u.Name+".")
}

// Logout signs the user out on every device and sends them to the
// welcome page. When their sessions cannot be ended it fails and they stay
// signed in.
func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) error {
	// End every session of the user, copies of this cookie included.
	if u, ok := current(r); ok {
		if err := h.users.EndSessions(r.Context(), u.ID); err != nil {
			return fmt.Errorf("logout: %w", err)
		}
	}

	// Clear this browser's cookie.
	if err := auth.Logout(w, r); err != nil {
		return fmt.Errorf("logout: %w", err)
	}

	return h.pages.Redirect(w, r, "/")
}

// emailKey returns the key attempts are counted under for email: a hash of
// it, normalised, so a long email still makes a short key.
func emailKey(email string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(email))))

	return hex.EncodeToString(sum[:])
}

// signIn puts u on the session, flashes status and redirects to where the
// user was going, or the dashboard.
func (h *Handlers) signIn(w http.ResponseWriter, r *http.Request, u users.User, status string) error {
	// Read where the user was going before Login deletes it.
	next := auth.Intended(r, "/dashboard")
	if err := auth.Login(w, r, users.Key(u)); err != nil {
		return fmt.Errorf("sign in: %w", err)
	}

	// Keep the number that ends with the user's next sign out.
	s := session.From(r)
	s.Put(numberKey, strconv.FormatInt(u.SessionNumber, 10))
	s.Flash("status", status)

	return h.pages.Redirect(w, r, next)
}

// back flashes err's field errors and the old input and sends the client back
// to the form, or to fallback. Any other error fails the request.
func (h *Handlers) back(w http.ResponseWriter, r *http.Request, err error, old map[string]string, fallback string) error {
	if _, ok := errors.AsType[*problem.Fields](err); !ok {
		return err
	}

	session.From(r).FlashErrors(err, old)

	return h.pages.Back(w, r, fallback)
}

// field returns a field error for path with detail.
func field(path, detail string) error {
	var errs validate.Errors
	errs.Add(path, detail)

	return errs.Err()
}
