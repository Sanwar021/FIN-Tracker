package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"finance-tracker/database"
	"golang.org/x/crypto/bcrypt"
)

type contextKey string

const userIDKey contextKey = "userID"

type AuthHandler struct {
	DB       *database.DB
	mu       sync.RWMutex
	sessions map[string]int64
}

func NewAuthHandler(db *database.DB) *AuthHandler {
	return &AuthHandler{DB: db, sessions: map[string]int64{}}
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if json.NewDecoder(r.Body).Decode(&c) != nil {
		jsonError(w, "Invalid request", 400)
		return
	}
	c.Username = strings.TrimSpace(c.Username)
	if len(c.Username) < 3 || len(c.Username) > 30 {
		jsonError(w, "Username must be 3–30 characters", 400)
		return
	}
	if len(c.Password) < 6 {
		jsonError(w, "Password must be at least 6 characters", 400)
		return
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(c.Password), bcrypt.DefaultCost)
	u, err := h.DB.CreateUser(c.Username, string(hash))
	if err != nil {
		jsonError(w, "Username already exists", 409)
		return
	}
	h.startSession(w, u.ID)
	jsonSuccess(w, map[string]interface{}{"id": u.ID, "username": u.Username}, 201)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if json.NewDecoder(r.Body).Decode(&c) != nil {
		jsonError(w, "Invalid request", 400)
		return
	}
	u, err := h.DB.GetUserByUsername(strings.TrimSpace(c.Username))
	if err != nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(c.Password)) != nil {
		jsonError(w, "Invalid username or password", 401)
		return
	}
	h.startSession(w, u.ID)
	jsonSuccess(w, map[string]interface{}{"id": u.ID, "username": u.Username}, 200)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("fintrack_session"); err == nil {
		h.mu.Lock()
		delete(h.sessions, c.Value)
		h.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: "fintrack_session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	jsonSuccess(w, map[string]string{"message": "Logged out"}, 200)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	u, err := h.DB.GetUserByID(UserID(r))
	if err != nil {
		jsonError(w, "Unauthorized", 401)
		return
	}
	jsonSuccess(w, map[string]interface{}{"id": u.ID, "username": u.Username, "avatar": u.Avatar}, 200)
}

func (h *AuthHandler) Avatar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, "Method not allowed", 405)
		return
	}
	var body struct {
		Avatar string `json:"avatar"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&body) != nil {
		jsonError(w, "Invalid image", 400)
		return
	}
	if !strings.HasPrefix(body.Avatar, "data:image/") || len(body.Avatar) > 1400000 {
		jsonError(w, "Image must be under 1 MB", 400)
		return
	}
	if err := h.DB.UpdateUserAvatar(UserID(r), body.Avatar); err != nil {
		jsonError(w, "Could not save picture", 500)
		return
	}
	jsonSuccess(w, map[string]string{"avatar": body.Avatar}, 200)
}

func (h *AuthHandler) startSession(w http.ResponseWriter, id int64) {
	b := make([]byte, 32)
	rand.Read(b)
	token := hex.EncodeToString(b)
	h.mu.Lock()
	h.sessions[token] = id
	h.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "fintrack_session", Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: time.Now().Add(30 * 24 * time.Hour)})
}

func (h *AuthHandler) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("fintrack_session")
		if err != nil {
			jsonError(w, "Unauthorized", 401)
			return
		}
		h.mu.RLock()
		id, ok := h.sessions[c.Value]
		h.mu.RUnlock()
		if !ok {
			jsonError(w, "Unauthorized", 401)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey, id)))
	})
}

func (h *AuthHandler) ProtectAPI(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api/auth/login" || r.URL.Path == "/api/auth/register" || r.URL.Path == "/api/auth/logout" {
			next.ServeHTTP(w, r)
			return
		}
		h.RequireAuth(next).ServeHTTP(w, r)
	})
}

func UserID(r *http.Request) int64 { id, _ := r.Context().Value(userIDKey).(int64); return id }
