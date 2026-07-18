package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"keys_keeper/internal/db"
	"keys_keeper/internal/model"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const CookieName = "kk_session"

type Auth struct {
	DB       *db.DB
	Password string
	TTL      time.Duration

	// ponytail: single-process rate limit
	mu    sync.Mutex
	fails map[string][]time.Time
}

func New(database *db.DB, password string, ttl time.Duration) *Auth {
	return &Auth{
		DB:       database,
		Password: password,
		TTL:      ttl,
		fails:    map[string][]time.Time{},
	}
}

func (a *Auth) limited(ip string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	cut := now.Add(-1 * time.Minute)
	xs := a.fails[ip]
	j := 0
	for _, t := range xs {
		if t.After(cut) {
			xs[j] = t
			j++
		}
	}
	xs = xs[:j]
	a.fails[ip] = xs
	return len(xs) >= 20
}

func (a *Auth) recordFail(ip string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.fails[ip] = append(a.fails[ip], time.Now())
}

func (a *Auth) CheckPassword(pw string) bool {
	p := a.Password
	if strings.HasPrefix(p, "$2a$") || strings.HasPrefix(p, "$2b$") || strings.HasPrefix(p, "$2y$") {
		return bcrypt.CompareHashAndPassword([]byte(p), []byte(pw)) == nil
	}
	return subtle.ConstantTimeCompare([]byte(p), []byte(pw)) == 1
}

func (a *Auth) Login(w http.ResponseWriter, r *http.Request, password string) error {
	ip := clientIP(r)
	if a.limited(ip) {
		return fmt.Errorf("too many attempts")
	}
	if !a.CheckPassword(password) {
		a.recordFail(ip)
		return fmt.Errorf("invalid password")
	}
	id, err := randomToken(32)
	if err != nil {
		return err
	}
	exp := time.Now().Add(a.TTL)
	if err := a.DB.CreateSession(id, exp); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
		Expires:  exp,
		MaxAge:   int(a.TTL.Seconds()),
	})
	return nil
}

func (a *Auth) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(CookieName); err == nil && c.Value != "" {
		_ = a.DB.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}

func (a *Auth) SessionOK(r *http.Request) bool {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		return false
	}
	ok, err := a.DB.ValidSession(c.Value)
	return err == nil && ok
}

func (a *Auth) APIKeyOK(r *http.Request) bool {
	key := extractAPIKey(r)
	if key == "" {
		return false
	}
	ip := clientIP(r)
	if a.limited(ip) {
		return false
	}
	hash, _, _, err := a.DB.GetAPIKeyMeta()
	if err != nil || hash == "" {
		return false
	}
	if subtle.ConstantTimeCompare([]byte(hashAPIKey(key)), []byte(hash)) != 1 {
		a.recordFail(ip)
		return false
	}
	return true
}

func (a *Auth) Authenticated(r *http.Request) bool {
	return a.SessionOK(r) || a.APIKeyOK(r)
}

func (a *Auth) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if a.Authenticated(c.Request) {
			c.Next()
			return
		}
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	}
}

func (a *Auth) Me(r *http.Request) model.Me {
	m := model.Me{LoggedIn: a.SessionOK(r) || a.APIKeyOK(r)}
	hash, prefix, created, err := a.DB.GetAPIKeyMeta()
	if err == nil && hash != "" {
		m.APIKeyEnabled = true
		m.APIKeyPrefix = prefix
		m.APIKeyCreated = created
	}
	return m
}

func (a *Auth) GenerateAPIKey() (*model.APIKeyResult, error) {
	raw, err := randomToken(24)
	if err != nil {
		return nil, err
	}
	key := "kk_admin_" + raw
	prefix := key[:min(12, len(key))]
	h := hashAPIKey(key)
	created, err := a.DB.SetAPIKey(h, prefix)
	if err != nil {
		return nil, err
	}
	return &model.APIKeyResult{Key: key, Prefix: prefix, CreatedAt: created}, nil
}

func (a *Auth) ClearAPIKey() error {
	return a.DB.ClearAPIKey()
}

func (a *Auth) SetPassword(pw string) {
	a.Password = pw
}

func (a *Auth) ClearAllSessions() error {
	return a.DB.DeleteAllSessions()
}

func extractAPIKey(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(strings.ToLower(h), "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return strings.TrimSpace(r.Header.Get("X-Api-Key"))
}

func hashAPIKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func clientIP(r *http.Request) string {
	if x := r.Header.Get("X-Forwarded-For"); x != "" {
		return strings.TrimSpace(strings.Split(x, ",")[0])
	}
	return r.RemoteAddr
}
