package account

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"go.vel.build/velocity/crypt"
	"go.vel.build/velocity/ratelimit"
	"go.vel.build/velocity/web"

	"example.com/velocity-app/internal/users"
)

// The known-browser cookie: its name, what it is sealed for, how long it
// knows an account and how many accounts it holds.
const (
	knownCookie  = "__Host-known"
	knownPurpose = "login:known-browser"
	knownFor     = 180 * 24 * time.Hour
	knownMax     = 10
)

// Limits holds back password guesses. An account has one count for the
// browsers that signed in to it before and others for everybody else, so a
// stranger who guesses wrong cannot keep the owner out.
type Limits struct {
	keys *crypt.Keyring
	// Address limits the sign ins and sign ups of one address.
	Address *ratelimit.Limiter
	// known limits the known browsers of one account together, pair one
	// address on one email, and total one email over all addresses.
	known, pair, total *ratelimit.Limiter
}

// NewLimits returns the sign in limits, counted in store.
func NewLimits(keys *crypt.Keyring, store ratelimit.Store) (*Limits, error) {
	var errs []error
	limit := func(name string, rate int, per time.Duration) *ratelimit.Limiter {
		l, err := ratelimit.New(ratelimit.Config{Name: name, Rate: rate, Per: per, Burst: rate}, store)
		errs = append(errs, err)

		return l
	}

	l := &Limits{
		keys:    keys,
		Address: limit("login", 10, time.Minute),
		known:   limit("login-known", 10, 15*time.Minute),
		pair:    limit("login-pair", 10, 15*time.Minute),
		total:   limit("login-total", 100, time.Hour),
	}

	return l, errors.Join(errs...)
}

// allow counts one sign in to email. It fails with 429 over a limit, and with
// 503 when it cannot count.
func (l *Limits) allow(w http.ResponseWriter, r *http.Request, email string) error {
	email = users.Normal(email)

	// A known browser uses the account's own count first. Past it, it is
	// treated as any other.
	if slices.ContainsFunc(l.accounts(r), func(a account) bool { return a.Key == accountKey(email) }) {
		if ok, _, err := l.known.Allow(r.Context(), email); ok && err == nil {
			return nil
		}
	}

	// The total comes last, so one address alone cannot use it up.
	addr := ratelimit.ClientIP(r)
	if err := web.Allow(w, r, l.Address, addr); err != nil {
		return err
	}

	if err := web.Allow(w, r, l.pair, addr+"|"+email); err != nil {
		return err
	}

	return web.Allow(w, r, l.total, email)
}

// account is one account the known-browser cookie holds.
type account struct {
	Key   string
	Until time.Time
}

// accountKey returns a short key for email, so the cookie stays small.
func accountKey(email string) string {
	sum := sha256.Sum256([]byte(users.Normal(email)))

	return base64.RawStdEncoding.EncodeToString(sum[:])
}

// accounts returns the accounts the request's browser signed in to before. A
// cookie that was changed or sealed with another APP_KEY holds none.
func (l *Limits) accounts(r *http.Request) []account {
	c, err := r.Cookie(knownCookie)
	if err != nil {
		return nil
	}

	plain, err := l.keys.Decrypt(knownPurpose, c.Value)
	if err != nil {
		return nil
	}

	var list []account
	if err := json.Unmarshal(plain, &list); err != nil {
		return nil
	}

	return slices.DeleteFunc(list, func(a account) bool { return time.Now().After(a.Until) })
}

// remember puts email first in the known-browser cookie, which keeps the last
// knownMax accounts. The cookie signs nobody in.
func (l *Limits) remember(w http.ResponseWriter, r *http.Request, email string) error {
	// Add the account to the ones the browser has.
	key := accountKey(email)
	old := slices.DeleteFunc(l.accounts(r), func(a account) bool { return a.Key == key })
	list := append([]account{{Key: key, Until: time.Now().Add(knownFor)}}, old...)

	// Seal the list.
	plain, err := json.Marshal(list[:min(len(list), knownMax)])
	if err != nil {
		return err
	}

	sealed, err := l.keys.Encrypt(knownPurpose, plain)
	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name: knownCookie, Value: sealed, Path: "/", MaxAge: int(knownFor.Seconds()),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})

	return nil
}
