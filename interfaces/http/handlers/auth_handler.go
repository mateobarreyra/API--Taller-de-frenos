package handlers

import (
	"net/http"

	"taller-frenos-api/application"
	"taller-frenos-api/domain"
)

type AuthHandler struct {
	uc *application.AuthUseCase
}

func NewAuthHandler(uc *application.AuthUseCase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req application.LoginRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	tokens, err := h.uc.Login(r.Context(), req)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, tokens)
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req application.RefreshTokenRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	tokens, err := h.uc.Refresh(r.Context(), req)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, tokens)
}

func (h *AuthHandler) RegistrarUsuario(w http.ResponseWriter, r *http.Request) {
	var req application.RegistrarUsuarioRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	creado, err := h.uc.RegistrarUsuario(r.Context(), req)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, creado)
}

func (h *AuthHandler) Perfil(w http.ResponseWriter, r *http.Request) {
	claims, ok := application.GetUserClaims(r.Context())
	if !ok {
		WriteError(w, domain.ErrNoAutorizado)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"user_id":  claims.UserID,
		"username": claims.Username,
		"rol":      claims.Rol,
	})
}
