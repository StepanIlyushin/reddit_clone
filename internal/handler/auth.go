package handler

import (
	"encoding/json"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Admin    bool   `json:"admin,omitempty"`
}

type account struct {
	user         User
	passwordHash []byte
}

type Request struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type ValidationError struct {
	Location string `json:"location"`
	Param    string `json:"param"`
	Msg      string `json:"msg"`
}

var jwtSecret []byte

func init() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("FATAL ERROR: JWT_SECRET environment variable is not set. The server cannot start")
	}
	jwtSecret = []byte(secret)
}

type SessionClaims struct {
	User User `json:"user"`
	jwt.RegisteredClaims
}

type AuthHandler struct {
	mu    sync.RWMutex
	users map[string]account
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		users: make(map[string]account),
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	var request *Request
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&request); err != nil || request == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	var validationErrors []ValidationError

	validUsername, _ := regexp.MatchString(`^[a-zA-Z0-9_-]{1,32}$`, request.Username)
	if !validUsername {
		validationErrors = append(validationErrors, ValidationError{
			Location: "body",
			Param:    "username",
			Msg:      "must be 1-32 letters, digits, underscores or hyphens",
		})
	}
	if request.Password == "" {
		validationErrors = append(validationErrors, ValidationError{
			Location: "body",
			Param:    "password",
			Msg:      "is required",
		})
	} else if len(request.Password) < 8 || len(request.Password) > 72 {
		validationErrors = append(validationErrors, ValidationError{
			Location: "body",
			Param:    "password",
			Msg:      "must be between 8 and 72 characters",
		})
	}

	if len(validationErrors) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string][]ValidationError{
			"errors": validationErrors,
		})
		return
	}

	usernameLower := strings.ToLower(request.Username)

	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.users[usernameLower]; exists {
		writeJSON(w, http.StatusUnprocessableEntity, map[string][]ValidationError{
			"errors": []ValidationError{
				ValidationError{
					Location: "body",
					Param:    "username",
					Msg:      "already exists",
				},
			},
		})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)

	if err != nil {
		log.Printf("bcrypt errror: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	u := User{ID: strconv.Itoa(len(h.users) + 1), Username: request.Username}
	h.users[usernameLower] = account{user: u, passwordHash: hashedPassword}

	now := time.Now()
	claims := &SessionClaims{
		User: u,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		log.Printf("sign token: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "cannot sign token"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"token": tokenString,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	var request *Request
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&request); err != nil || request == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	var validationErrors []ValidationError

	validUsername, _ := regexp.MatchString(`^[a-zA-Z0-9_-]{1,32}$`, request.Username)
	if !validUsername {
		validationErrors = append(validationErrors, ValidationError{
			Location: "body",
			Param:    "username",
			Msg:      "must be 1-32 letters, digits, underscores or hyphens",
		})
	}
	if request.Password == "" {
		validationErrors = append(validationErrors, ValidationError{
			Location: "body",
			Param:    "password",
			Msg:      "is required",
		})
	} else if len(request.Password) < 8 || len(request.Password) > 72 {
		validationErrors = append(validationErrors, ValidationError{
			Location: "body",
			Param:    "password",
			Msg:      "must be between 8 and 72 characters",
		})
	}

	if len(validationErrors) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string][]ValidationError{
			"errors": validationErrors,
		})
		return
	}

	usernameLower := strings.ToLower(request.Username)

	h.mu.RLock()
	userAcc, exists := h.users[usernameLower]
	h.mu.RUnlock()

	if !exists {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "user not found",
		})
		return
	}

	err = bcrypt.CompareHashAndPassword(userAcc.passwordHash, []byte(request.Password))
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "invalid password",
		})
		return
	}

	now := time.Now()
	claims := &SessionClaims{
		User: userAcc.user,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		log.Printf("sign token: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "cannot sign token"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"token": tokenString,
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("encode response: %v", err)
	}
}
