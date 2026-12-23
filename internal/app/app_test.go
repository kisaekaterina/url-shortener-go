package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func call(h http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func requireStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("status = %d, want %d; body: %s", w.Code, want, w.Body.String())
	}
}

func TestShortenRedirectList(t *testing.T) {
	h := New()
	first := call(h, "POST", "/api/shorten", `{"url":"https://example.com/long/path"}`, nil)
	requireStatus(t, first, 201)
	cookies := first.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "user_id" {
		t.Fatalf("cookie missing: %v", cookies)
	}
	var answer map[string]string
	if err := json.Unmarshal(first.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	short := answer["result"]
	if !strings.HasPrefix(short, baseURL + "/") || short == baseURL + "/" {
		t.Fatalf("unexpected short URL: %q", short)
	}
	redirect := call(h, "GET", short, "", nil)
	requireStatus(t, redirect, 307)
	if redirect.Header().Get("Location") != "https://example.com/long/path" {
		t.Fatal("wrong redirect location")
	}
	requireStatus(t, call(h, "GET", "/unknown", "", nil), 404)

	second := call(h, "POST", "/api/shorten", `{"url":"https://example.org/another"}`, cookies[0])
	requireStatus(t, second, 201)
	if len(second.Result().Cookies()) != 0 {
		t.Fatal("valid cookie was replaced")
	}
	other := call(h, "POST", "/api/shorten", `{"url":"https://example.net/private"}`, nil)
	requireStatus(t, other, 201)
	list := call(h, "GET", "/api/user/urls", "", cookies[0])
	requireStatus(t, list, 200)
	var links []UserURL
	if err := json.Unmarshal(list.Body.Bytes(), &links); err != nil {
		t.Fatal(err)
	}
	if len(links) != 2 || links[0].ShortURL != short || links[0].OriginalURL != "https://example.com/long/path" || links[1].OriginalURL != "https://example.org/another" || links[1].ShortURL == short {
		t.Fatalf("wrong user links: %+v", links)
	}
	otherCookies := other.Result().Cookies()
	if len(otherCookies) != 1 || otherCookies[0].Value == cookies[0].Value {
		t.Fatal("second user cookie is not unique")
	}
	otherList := call(h, "GET", "/api/user/urls", "", otherCookies[0])
	requireStatus(t, otherList, 200)
	var otherLinks []UserURL
	if err := json.Unmarshal(otherList.Body.Bytes(), &otherLinks); err != nil {
		t.Fatal(err)
	}
	if len(otherLinks) != 1 || otherLinks[0].OriginalURL != "https://example.net/private" {
		t.Fatalf("wrong second-user list: %+v", otherLinks)
	}
}

func TestUserCookieCases(t *testing.T) {
	h := New()
	for _, tc := range []struct {
		name string
		cookie *http.Cookie
		status int
	}{
		{"missing", nil, 204},
		{"empty", &http.Cookie{Name: "user_id", Value: ""}, 401},
		{"malformed", &http.Cookie{Name: "user_id", Value: "broken"}, 401},
		{"missing ID", &http.Cookie{Name: "user_id", Value: ":abcd"}, 401},
		{"bad signature", &http.Cookie{Name: "user_id", Value: "fake:abcd"}, 204},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := call(h, "GET", "/api/user/urls", "", tc.cookie)
			requireStatus(t, w, tc.status)
			if tc.status == 204 {
				if w.Body.Len() != 0 || len(w.Result().Cookies()) != 1 {
					t.Fatal("expected empty response with new cookie")
				}
				requireStatus(t, call(h, "GET", "/api/user/urls", "", w.Result().Cookies()[0]), 204)
			}
		})
	}
	bad := &http.Cookie{Name: "user_id", Value: "bad:00"}
	w := call(h, "POST", "/api/shorten", `{"url":"https://example.com"}`, bad)
	requireStatus(t, w, 201)
	if len(w.Result().Cookies()) != 1 || w.Result().Cookies()[0].Value == bad.Value {
		t.Fatal("invalid cookie was not replaced")
	}
}

func TestInvalidRequests(t *testing.T) {
	h := New()
	for _, body := range []string{"{", "{}", `{"url":"/relative"}`, `{"url":"javascript:alert(1)"}`, `{"url":"https://example.com"}{}`} {
		requireStatus(t, call(h, "POST", "/api/shorten", body, nil), 400)
	}
}
