package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"
)

const tokenTTL = 8 * time.Hour

type signinRequest struct {
	Password string `json:"password"`
}

type tokenPayload struct {
	Hash string `json:"hash"`
	Exp  int64  `json:"exp"`
}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req signinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	password := os.Getenv("TODO_PASSWORD")
	if password == "" || req.Password != password {
		writeError(w, http.StatusUnauthorized, errors.New("invalid password"))
		return
	}

	token, err := makeToken(password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		password := os.Getenv("TODO_PASSWORD")
		if password == "" {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil || !validToken(cookie.Value, password) {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}

func makeToken(password string) (string, error) {
	header, err := encodeJSON(map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	})
	if err != nil {
		return "", err
	}

	payload, err := encodeJSON(tokenPayload{
		Hash: passwordHash(password),
		Exp:  time.Now().Add(tokenTTL).Unix(),
	})
	if err != nil {
		return "", err
	}

	unsigned := header + "." + payload
	signature := sign(unsigned, password)
	return unsigned + "." + signature, nil
}

func validToken(token string, password string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}

	unsigned := parts[0] + "." + parts[1]
	expectedSig := sign(unsigned, password)
	if !hmac.Equal([]byte(expectedSig), []byte(parts[2])) {
		return false
	}

	var payload tokenPayload
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return false
	}
	if payload.Exp < time.Now().Unix() {
		return false
	}

	return hmac.Equal([]byte(payload.Hash), []byte(passwordHash(password)))
}

func encodeJSON(value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func sign(unsigned string, password string) string {
	mac := hmac.New(sha256.New, []byte(password))
	_, _ = mac.Write([]byte(unsigned))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func passwordHash(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}
