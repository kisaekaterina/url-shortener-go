package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
)

const CookieName = "user_id"

// A fixed key is used only for this educational local service.
const secretKey = "url-shortener-learning-secret"

var (
	ErrMalformed = errors.New("malformed cookie")
	ErrSignature = errors.New("incorrect cookie signature")
)

func sign(id string) []byte {
	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write([]byte(id))
	return mac.Sum(nil)
}

func Read(r *http.Request) (string, error) {
	cookie, err := r.Cookie(CookieName)
	if err != nil {
		return "", err
	}
	id, signature, ok := strings.Cut(cookie.Value, ":")
	if !ok || strings.TrimSpace(id) == "" || signature == "" || strings.Contains(signature, ":") {
		return "", ErrMalformed
	}
	actual, err := hex.DecodeString(signature)
	if err != nil || !hmac.Equal(sign(id), actual) {
		return "", ErrSignature
	}
	return id, nil
}

func Issue(w http.ResponseWriter, r *http.Request) (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(bytes[:])
	http.SetCookie(w, &http.Cookie{
		Name: CookieName,
		Value: id + ":" + hex.EncodeToString(sign(id)),
		Path: "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure: r.TLS != nil,
	})
	return id, nil
}
