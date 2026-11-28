package handler

import (
	"encoding/json"
	"io"
	"log"
	"mime"
	"net/http"
	"redditclone/internal/httputil"
	"redditclone/internal/user"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type account struct {
	user         user.User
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

type AuthHandler struct {
	mu        sync.RWMutex
	users     map[string]account
	jwtSecret []byte
}

func NewAuthHandler(jwtSecret []byte) *AuthHandler {
	return &AuthHandler{
		users:     make(map[string]account),
		jwtSecret: jwtSecret,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	var request *Request
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&request); err != nil || request == nil {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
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
		httputil.WriteJSON(w, http.StatusUnprocessableEntity, map[string][]ValidationError{
			"errors": validationErrors,
		})
		return
	}

	usernameLower := strings.ToLower(request.Username)

	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.users[usernameLower]; exists {
		httputil.WriteJSON(w, http.StatusUnprocessableEntity, map[string][]ValidationError{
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
		log.Printf("bcrypt error: %v", err)
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	u := user.User{ID: strconv.Itoa(len(h.users) + 1), Username: request.Username}
	h.users[usernameLower] = account{user: u, passwordHash: hashedPassword}

	now := time.Now()
	claims := &user.SessionClaims{
		User: u,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(h.jwtSecret)
	if err != nil {
		log.Printf("sign token: %v", err)
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "cannot sign token"})
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]string{
		"token": tokenString,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	var request *Request
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&request); err != nil || request == nil {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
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
		httputil.WriteJSON(w, http.StatusUnprocessableEntity, map[string][]ValidationError{
			"errors": validationErrors,
		})
		return
	}

	usernameLower := strings.ToLower(request.Username)

	h.mu.RLock()
	userAcc, exists := h.users[usernameLower]
	h.mu.RUnlock()

	if !exists {
		httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "user not found",
		})
		return
	}

	err = bcrypt.CompareHashAndPassword(userAcc.passwordHash, []byte(request.Password))
	if err != nil {
		httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"message": "invalid password",
		})
		return
	}

	now := time.Now()
	claims := &user.SessionClaims{
		User: userAcc.user,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(h.jwtSecret)
	if err != nil {
		log.Printf("sign token: %v", err)
		httputil.WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": "cannot sign token"})
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{
		"token": tokenString,
	})
}
