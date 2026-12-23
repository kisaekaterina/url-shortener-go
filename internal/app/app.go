package app

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"

	"github.com/kisaekaterina/url-shortener-go/internal/auth"
	"github.com/kisaekaterina/url-shortener-go/internal/storage"
)

const baseURL = "http://localhost:8080"

type service struct {
	store *storage.Memory
}

type UserURL struct {
	ShortURL string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

func New() http.Handler {
	s := &service{store: storage.New()}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/shorten", s.shorten)
	mux.HandleFunc("GET /api/user/urls", s.list)
	mux.HandleFunc("GET /{id}", s.redirect)
	return mux
}

func sendJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("response encoding: %v", err)
	}
}

func (s *service) shorten(w http.ResponseWriter, r *http.Request) {
	var input struct {
		URL string `json:"url"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		http.Error(w, "expected one JSON object", http.StatusBadRequest)
		return
	}
	parsed, err := url.Parse(input.URL)
	if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		http.Error(w, "HTTP or HTTPS URL required", http.StatusBadRequest)
		return
	}
	user, err := auth.Read(r)
	if err != nil {
		user, err = auth.Issue(w, r)
		if err != nil {
			log.Print(err)
			http.Error(w, "could not create user", http.StatusInternalServerError)
			return
		}
	}
	id, err := s.store.Add(user, input.URL)
	if err != nil {
		log.Print(err)
		http.Error(w, "could not shorten URL", http.StatusInternalServerError)
		return
	}
	sendJSON(w, http.StatusCreated, map[string]string{"result": baseURL + "/" + id})
}

func (s *service) redirect(w http.ResponseWriter, r *http.Request) {
	original, ok := s.store.Get(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, original, http.StatusTemporaryRedirect)
}

func (s *service) list(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, err := auth.Read(r)
	if errors.Is(err, auth.ErrMalformed) {
		http.Error(w, "invalid user cookie", http.StatusUnauthorized)
		return
	}
	if err != nil {
		user, err = auth.Issue(w, r)
		if err != nil {
			log.Print(err)
			http.Error(w, "could not create user", http.StatusInternalServerError)
			return
		}
	}
	links := s.store.List(user)
	if len(links) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	result := make([]UserURL, 0, len(links))
	for _, link := range links {
		result = append(result, UserURL{ShortURL: baseURL + "/" + link.ID, OriginalURL: link.Original})
	}
	sendJSON(w, http.StatusOK, result)
}
