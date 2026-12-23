package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCookieSignature(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	id, err := Issue(rec, req)
	if err != nil {
		t.Fatal(err)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != CookieName || !cookies[0].HttpOnly {
		t.Fatalf("unexpected cookies: %v", cookies)
	}
	req.AddCookie(cookies[0])
	got, err := Read(req)
	if err != nil || got != id {
		t.Fatalf("ID = %q, err = %v", got, err)
	}
	_, signature, _ := strings.Cut(cookies[0].Value, ":")
	tampered := httptest.NewRequest(http.MethodGet, "/", nil)
	tampered.AddCookie(&http.Cookie{Name: CookieName, Value: id + "x:" + signature})
	if _, err := Read(tampered); !errors.Is(err, ErrSignature) {
		t.Fatalf("tampered cookie accepted: %v", err)
	}
}
