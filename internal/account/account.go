package account

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"time"

	"chess-instructor/internal/store"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	username        = regexp.MustCompile("^[a-z0-9_]{3,32}$")
)

type Service struct{ Pool *pgxpool.Pool }
type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
type Preferences struct {
	Goal       string `json:"goal"`
	Experience string `json:"experience"`
	Minutes    int32  `json:"minutes"`
	Language   string `json:"language"`
	Timezone   string `json:"timezone"`
	AISharing  bool   `json:"aiSharing"`
}
type Update struct {
	store.CommandMeta
	Preferences
}
type Session struct {
	Exam     string `json:"exam,omitempty"`
	Username string `json:"username"`
	CSRF     string `json:"csrf"`
	Revision int32  `json:"revision"`
	Preferences
}

func digest(token string) []byte {
	d := sha256.Sum256([]byte(token))
	return d[:]
}
func CSRF(token string) string { return hex.EncodeToString(digest("csrf:" + token)) }
func hash(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
}

func (s Service) Authenticate(ctx context.Context, register bool, c Credentials, old string) (string, error) {
	c.Username = strings.ToLower(c.Username)
	if !username.MatchString(c.Username) || len(c.Password) < 12 || len(c.Password) > 256 {
		return "", store.ErrInvalid
	}
	token := rand.Text()
	var id int64
	var reg store.RegisterParams
	if register {
		salt := make([]byte, 16)
		rand.Read(salt)
		reg = store.RegisterParams{Username: c.Username, Salt: salt, PasswordHash: hash(c.Password, salt)}
	} else {
		row, err := store.New(s.Pool).Credentials(ctx, c.Username)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return "", err
		}
		if subtle.ConstantTimeCompare(row.PasswordHash, hash(c.Password, row.Salt)) != 1 || err != nil {
			return "", ErrUnauthorized
		}
		id = row.ID
	}
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		if register {
			var err error
			id, err = q.Register(ctx, reg)
			if errors.Is(err, pgx.ErrNoRows) {
				return store.ErrConflict
			}
			if err != nil {
				return err
			}
			if err = q.CreateSettings(ctx, id); err != nil {
				return err
			}
			if err = q.CreateConsent(ctx, id); err != nil {
				return err
			}
		}
		if old != "" {
			if err := q.Logout(ctx, digest(old)); err != nil {
				return err
			}
		}
		if err := q.Login(ctx, store.LoginParams{Digest: digest(token), Owner: id}); err != nil {
			return err
		}
		return q.Audit(ctx, store.AuditParams{Actor: id, Action: "login"})
	})
	return token, err
}

func (s Service) Actor(ctx context.Context, token string) (store.ActorRow, error) {
	if token == "" {
		return store.ActorRow{}, ErrUnauthorized
	}
	actor, err := store.New(s.Pool).Actor(ctx, digest(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return actor, ErrUnauthorized
	}
	return actor, err
}
func (s Service) Logout(ctx context.Context, token string) error {
	return store.New(s.Pool).Logout(ctx, digest(token))
}
func (s Service) Session(ctx context.Context, a store.ActorRow, token string) (Session, error) {
	p, err := store.New(s.Pool).Profile(ctx, a.ID)
	return Session{a.Exam, a.Username, CSRF(token), p.Revision, Preferences{p.Goal, p.Experience, p.Minutes, p.Language, p.Timezone, p.AiSharing}}, err
}
func (s Service) Save(ctx context.Context, a store.ActorRow, c Update) error {
	if _, err := time.LoadLocation(c.Timezone); err != nil || c.Timezone == "" || c.Timezone == "Local" || len(c.Goal) > 300 || len(c.Language) > 64 || strings.TrimSpace(c.Language) == "" || c.Minutes < 1 || c.Minutes > 1440 {
		return store.ErrInvalid
	}
	switch c.Experience {
	case "beginner", "intermediate", "advanced":
	default:
		return store.ErrInvalid
	}
	_, _, err := store.Execute(ctx, s.Pool, a.ID, c.CommandMeta, "settings", c, func(q *store.Queries) (string, int32, error) {
		n, err := q.UpdateProfile(ctx, store.UpdateProfileParams{Owner: a.ID, Goal: c.Goal, Experience: c.Experience, Minutes: c.Minutes, Language: c.Language, Timezone: c.Timezone, Revision: c.Revision})
		if err != nil {
			return "", 0, err
		}
		if n != 1 {
			return "", 0, store.ErrConflict
		}
		if !c.AISharing {
			previous, err := q.Profile(ctx, a.ID)
			if err != nil {
				return "", 0, err
			}
			if previous.AiSharing {
				if err = q.RevokePending(ctx, a.ID); err != nil {
					return "", 0, err
				}
			}
		}
		if err = q.SetConsent(ctx, store.SetConsentParams{Owner: a.ID, AiSharing: c.AISharing}); err != nil {
			return "", 0, err
		}
		return "", c.Revision + 1, q.Audit(ctx, store.AuditParams{Actor: a.ID, Action: "settings_changed"})
	})
	return err
}
func (s Service) AdminCheck(ctx context.Context, a store.ActorRow) error {
	if a.Role != "admin" {
		return ErrForbidden
	}
	return store.New(s.Pool).Audit(ctx, store.AuditParams{Actor: a.ID, Action: "admin_check"})
}
