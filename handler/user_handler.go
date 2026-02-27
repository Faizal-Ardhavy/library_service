package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ordent/models"

	"fmt"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

type LoginRequest struct {
	// Accept either "email" or "username" (treated as email for now).
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Message string      `json:"message"`
	Token   string      `json:"token"`
	User    interface{} `json:"user"`
}

// LoginHandler authenticates a user with email/username + password, then issues a JWT.
func LoginHandler(userModel *models.UserModel, secret []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if userModel == nil {
			http.Error(w, "user model is nil", http.StatusInternalServerError)
			return
		}
		if len(secret) == 0 {
			http.Error(w, "JWT secret is not configured", http.StatusInternalServerError)
			return
		}

		var req LoginRequest
		dec := json.NewDecoder(r.Body)
		fmt.Println("Received login request:", req)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		identifier := strings.TrimSpace(req.Email)
		if identifier == "" {
			identifier = strings.TrimSpace(req.Username)
		}
		identifier = strings.ToLower(identifier)
		password := req.Password

		if identifier == "" || password == "" {
			http.Error(w, "email/username and password are required", http.StatusBadRequest)
			return
		}

		user, err := userModel.GetByEmail(r.Context(), identifier)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if !user.CheckPassword(password) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		expirationHours, _ := strconv.Atoi(os.Getenv("JWT_EXPIRATION_HOURS"))
		claims := jwt.MapClaims{
			"user_id":  user.ID,
			"email":    user.Email,
			"name":     user.Name,
			"is_admin": user.IsAdmin,
			"exp":      time.Now().Add(time.Duration(expirationHours) * time.Hour).Unix(),
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signedToken, err := token.SignedString(secret)
		if err != nil {
			http.Error(w, "failed to sign token", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(LoginResponse{
			Message: "Login successful",
			Token:   signedToken,
			User: map[string]any{
				"id":       user.ID,
				"name":     user.Name,
				"email":    user.Email,
				"is_admin": user.IsAdmin,
			},
		})
	}
}
