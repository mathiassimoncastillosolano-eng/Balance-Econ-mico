// Package auth gestiona hash de contraseñas, códigos de verificación y tokens JWT.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

func HashPassword(p string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(p), bcryptCost)
	return string(b), err
}

func CheckPassword(hash, p string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(p)) == nil
}

// Manager emite y valida tokens.
type Manager struct {
	secret []byte
	issuer string
}

func NewManager(secret, issuer string) *Manager {
	return &Manager{secret: []byte(secret), issuer: issuer}
}

type Claims struct {
	TokenVersion int `json:"tv"`
	jwt.RegisteredClaims
}

func (m *Manager) Issue(userID string, tokenVersion int, ttl time.Duration) (string, error) {
	now := time.Now()
	c := Claims{
		TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: userID, Issuer: m.issuer, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(m.secret)
}

var ErrInvalidToken = errors.New("token inválido")

func (m *Manager) Parse(token string) (*Claims, error) {
	var c Claims
	t, err := jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) { return m.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(m.issuer), jwt.WithExpirationRequired())
	if err != nil || !t.Valid || c.Subject == "" {
		return nil, ErrInvalidToken
	}
	return &c, nil
}

// NewResetCode genera un código numérico de 6 dígitos criptográficamente aleatorio.
func NewResetCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// HashCode devuelve HMAC-SHA256 del código atado al usuario, con el secreto del servidor.
func (m *Manager) HashCode(userID, code string) string {
	h := hmac.New(sha256.New, m.secret)
	h.Write([]byte(userID + ":" + code))
	return hex.EncodeToString(h.Sum(nil))
}

func (m *Manager) CodeMatches(userID, code, storedHash string) bool {
	return subtle.ConstantTimeCompare([]byte(m.HashCode(userID, code)), []byte(storedHash)) == 1
}
