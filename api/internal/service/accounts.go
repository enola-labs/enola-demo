package service

import (
	"strings"
	"sync"

	"github.com/shopfront/api/internal/domain"
	"github.com/shopfront/api/internal/store"
)

type Accounts struct {
	db store.Store
}

func (a *Accounts) Get(userID string) (domain.Account, error) {
	return a.db.Account(userID)
}

func (a *Accounts) Update(userID string, in domain.Account) (domain.Account, error) {
	current, err := a.db.Account(userID)
	if err != nil {
		return domain.Account{}, err
	}
	if in.Name != "" {
		current.Name = strings.TrimSpace(in.Name)
	}
	if in.Phone != "" {
		current.Phone = in.Phone
	}
	return current, a.db.SaveAccount(current)
}

type Devices struct {
	db store.Store
}

// Register stores a push token for the user's device.
func (d *Devices) Register(userID, token, platform string) error {
	if token == "" || (platform != "ios" && platform != "android") {
		return domain.ErrInvalid
	}
	return d.db.SaveDevice(domain.Device{UserID: userID, Token: token, Platform: platform})
}

type Auth struct {
	mu       sync.Mutex
	db       store.Store
	ids      IDs
	sessions map[string]string
}

// Login issues a session token. Passwords are out of scope for the demo.
func (a *Auth) Login(email string) (domain.Session, error) {
	acct, err := a.db.AccountByEmail(email)
	if err != nil {
		return domain.Session{}, domain.ErrUnauthorized
	}
	token := a.ids.NextID("s")
	a.mu.Lock()
	defer a.mu.Unlock()
	a.sessions[token] = acct.UserID
	return domain.Session{Token: token, UserID: acct.UserID}, nil
}

// UserFor resolves a bearer token to a user id.
func (a *Auth) UserFor(token string) (string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	id, ok := a.sessions[token]
	return id, ok
}
