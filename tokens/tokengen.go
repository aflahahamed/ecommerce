package tokens

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func Generate(id primitive.ObjectID) (string, error) {
	secret := os.Getenv("SECRET_KEY")
	if secret == "" || id.IsZero() {
		return "", errors.New("missing signing key or user ID")
	}
	now := time.Now()
	claims := jwt.RegisteredClaims{Subject: id.Hex(), IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour))}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func ValidateToken(raw string) (primitive.ObjectID, error) {
	secret := os.Getenv("SECRET_KEY")
	invalid := errors.New("invalid access token")
	if secret == "" {
		return primitive.NilObjectID, invalid
	}
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) { return []byte(secret), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil || !token.Valid {
		return primitive.NilObjectID, invalid
	}
	id, err := primitive.ObjectIDFromHex(claims.Subject)
	if err != nil || id.IsZero() {
		return primitive.NilObjectID, invalid
	}
	return id, nil
}
