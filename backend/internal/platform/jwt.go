package platform

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	jwtIssuer    = "geotemu"
	minSecretLen = 32
)

// Claims adalah isi token. PoskoID ikut disimpan supaya middleware/handler
// bisa membatasi akses ke data posko miliknya tanpa query tambahan.
type Claims struct {
	UserID  int64  `json:"uid"`
	PoskoID int64  `json:"posko_id"`
	Role    string `json:"role"`
	jwt.RegisteredClaims
}

type TokenManager struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time // bisa diganti di test
}

func NewTokenManager(secret string, ttl time.Duration) (*TokenManager, error) {
	if len(secret) < minSecretLen {
		return nil, fmt.Errorf("JWT_SECRET minimal %d karakter", minSecretLen)
	}
	if ttl <= 0 {
		return nil, errors.New("masa berlaku token harus lebih dari 0")
	}
	return &TokenManager{secret: []byte(secret), ttl: ttl, now: time.Now}, nil
}

// Issue membuat token HS256 untuk satu pengguna.
func (m *TokenManager) Issue(userID, poskoID int64, role string) (string, time.Time, error) {
	now := m.now()
	expires := now.Add(m.ttl)
	claims := Claims{
		UserID:  userID,
		PoskoID: poskoID,
		Role:    role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    jwtIssuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expires),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expires, nil
}

// Parse memverifikasi tanda tangan, algoritma (hanya HS256), issuer, dan masa berlaku.
func (m *TokenManager) Parse(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(*jwt.Token) (any, error) { return m.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(jwtIssuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(m.now),
	)
	if err != nil {
		return nil, err
	}
	if !token.Valid || claims.UserID <= 0 || claims.PoskoID <= 0 {
		return nil, errors.New("token tidak valid")
	}
	if claims.Role != RoleCoordinator && claims.Role != RoleVolunteer {
		return nil, errors.New("role pada token tidak dikenal")
	}
	return claims, nil
}
