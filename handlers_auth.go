package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"uuid"

	"github.com/Nika-commits/web-server/internal/auth"
	"github.com/Nika-commits/web-server/internal/database"
)

type LoginRequest struct {
	Email    string `json:"email,omitempty"`
	Password string `json:"password,omitempty"`
}

type refreshTokenResponse struct {
	Token string `json:"token"`
}

const (
	JwtExpirationTime          time.Duration = 1 * time.Hour       // 1 Hour sxpiration time
	RefreshTokenExpirationTime time.Duration = 60 * 24 * time.Hour // 60 days expiration time
)

func (cfg *apiConfig) loginHandler(w http.ResponseWriter, req *http.Request) {
	var body LoginRequest

	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Invalid Fields",
			Detail: "Login fields are invalid",
		}, http.StatusBadRequest)
		return
	}

	u, err := cfg.db.SearchUserByEmail(req.Context(), body.Email)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "User not found",
			Detail: fmt.Sprintf("User with email: %s does not exist", body.Email),
		}, http.StatusUnauthorized)
		return
	}
	match, err := auth.CheckPassword(body.Password, u.HashedPassword)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Server Error Occured",
			Detail: "Please try again later.",
		}, http.StatusInternalServerError)
		return
	}

	if !match {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Invalid email or password",
			Detail: "Please enter correct info.",
		}, http.StatusUnauthorized)
		return
	}

	token, err := auth.MakeJWT(uuid.UUID(u.ID), cfg.Secret, JwtExpirationTime)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Login Failed",
			Detail: "Failed to create a JSON web token.",
		}, http.StatusInternalServerError)
		return
	}

	refreshToken := auth.MakeRefreshToken()
	rt, err := cfg.db.CreateRefreshToken(req.Context(), database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    u.ID,
		ExpiresAt: time.Now().Add(RefreshTokenExpirationTime),
	})
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Login Failed",
			Detail: "Failed to create a refresh token.",
		}, http.StatusInternalServerError)
		return
	}

	EncodeAndRespond(w, LoginResponse{
		UserId:       u.ID.String(),
		Email:        u.Email,
		Token:        token,
		RefreshToken: rt.Token,
		IsChirpyRed:  u.IsChirpyRed,
		CreatedAt:    u.CreatedAt.Time.UTC().Truncate(time.Second),
		UpdatedAt:    u.UpdatedAt.Time.UTC().Truncate(time.Second),
	}, http.StatusOK)
}

func (cfg *apiConfig) refreshTokenHandler(w http.ResponseWriter, req *http.Request) {
	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Failed to get Bearer token",
			Detail: "Empty or malformed bearer tokrn",
		}, http.StatusBadRequest)
		return
	}
	user, err := cfg.db.GetUserFromRefreshToken(req.Context(), token)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Expired or Invalid Token",
			Detail: err.Error(),
		}, http.StatusUnauthorized)
		return
	}

	newJwtToken, err := auth.MakeJWT(uuid.UUID(user.ID), cfg.Secret, JwtExpirationTime)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Failed to create new JWT",
			Detail: "Failed to issue a new JWT token",
		}, http.StatusInternalServerError)
		return
	}

	EncodeAndRespond(w, refreshTokenResponse{
		Token: newJwtToken,
	}, http.StatusOK)
}

func (cfg *apiConfig) revokeAccessTokenHandler(w http.ResponseWriter, req *http.Request) {
	refreshToken, err := auth.GetBearerToken(req.Header)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Invalid Token",
			Detail: "Empty or malformed refresh token",
		}, http.StatusBadRequest)
		return
	}

	err = cfg.db.RevokeRefreshToken(req.Context(), refreshToken)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Invalid Token",
			Detail: "Invalid token",
		}, http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (cfg *apiConfig) GetUserIdAfterValidation(w http.ResponseWriter, headers http.Header) (uuid.UUID, bool) {
	bearerToken, err := auth.GetBearerToken(headers)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Unauthorized",
			Detail: "Empty or malformed user token",
		}, http.StatusUnauthorized)
		return uuid.Nil(), false
	}

	userId, err := auth.ValidateJWT(bearerToken, cfg.Secret)
	if err != nil {
		EncodeAndRespond(w, ErrorResponse{
			Title:  "Unauthorized",
			Detail: "Invalid token",
		}, http.StatusUnauthorized)
		return uuid.Nil(), false
	}

	return userId, true
}
