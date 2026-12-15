package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"taller-frenos-api/domain"
)

const (
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 7 * 24 * time.Hour
)

type contextKey string

const userClaimsContextKey contextKey = "auth_user_claims"

func WithUserClaims(ctx context.Context, claims *TokenClaims) context.Context {
	return context.WithValue(ctx, userClaimsContextKey, claims)
}

func GetUserClaims(ctx context.Context) (*TokenClaims, bool) {
	claims, ok := ctx.Value(userClaimsContextKey).(*TokenClaims)
	return claims, ok && claims != nil
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type RegistrarUsuarioRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Rol      string `json:"rol"` // "admin" | "operador"
}

type UsuarioResponse struct {
	ID       int32     `json:"id"`
	Username string    `json:"username"`
	Rol      string    `json:"rol"`
	CreadoEn time.Time `json:"creado_en"`
}

type TokenPairResponse struct {
	AccessToken  string          `json:"access_token"`
	RefreshToken string          `json:"refresh_token"`
	TokenType    string          `json:"token_type"`
	ExpiresIn    int64           `json:"expires_in"`
	Usuario      UsuarioResponse `json:"usuario"`
}

type TokenClaims struct {
	UserID    int32  `json:"user_id"`
	Username  string `json:"username"`
	Rol       string `json:"rol"`
	TokenType string `json:"token_type"` // "access" | "refresh"
	jwt.RegisteredClaims
}

type AuthUseCase struct {
	repo      domain.UsuarioRepository
	jwtSecret []byte
}

func NewAuthUseCase(repo domain.UsuarioRepository, jwtSecret string) *AuthUseCase {
	return &AuthUseCase{
		repo:      repo,
		jwtSecret: []byte(jwtSecret),
	}
}

func (uc *AuthUseCase) EnsureAdminInicial(ctx context.Context, username, password string) error {
	username = strings.TrimSpace(username)
	if username == "" || len(password) < 6 {
		return fmt.Errorf("%w: credenciales iniciales de admin inválidas", domain.ErrValidacion)
	}

	_, err := uc.repo.GetByUsername(ctx, username)
	if err == nil {
		return nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("error generando hash bcrypt inicial: %w", err)
	}

	_, err = uc.repo.Create(ctx, username, string(hash), "admin")
	if errors.Is(err, domain.ErrConflict) {
		return nil
	}
	return err
}

func (uc *AuthUseCase) RegistrarUsuario(ctx context.Context, req RegistrarUsuarioRequest) (UsuarioResponse, error) {
	username := strings.TrimSpace(req.Username)
	rol := strings.ToLower(strings.TrimSpace(req.Rol))

	if len(username) < 3 {
		return UsuarioResponse{}, fmt.Errorf("%w: el username debe tener al menos 3 caracteres", domain.ErrValidacion)
	}
	if len(req.Password) < 6 {
		return UsuarioResponse{}, fmt.Errorf("%w: la contraseña debe tener al menos 6 caracteres", domain.ErrValidacion)
	}
	if rol != "admin" && rol != "operador" {
		return UsuarioResponse{}, fmt.Errorf("%w: rol inválido (use admin u operador)", domain.ErrValidacion)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return UsuarioResponse{}, fmt.Errorf("error encriptando contraseña: %w", err)
	}

	creado, err := uc.repo.Create(ctx, username, string(hash), rol)
	if err != nil {
		return UsuarioResponse{}, err
	}

	return UsuarioResponse{
		ID:       creado.ID,
		Username: creado.Username,
		Rol:      creado.Rol,
		CreadoEn: creado.CreadoEn,
	}, nil
}

func (uc *AuthUseCase) Login(ctx context.Context, req LoginRequest) (TokenPairResponse, error) {
	username := strings.TrimSpace(req.Username)
	if username == "" || req.Password == "" {
		return TokenPairResponse{}, domain.ErrCredencialesInvalidas
	}

	usuario, err := uc.repo.GetByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return TokenPairResponse{}, domain.ErrCredencialesInvalidas
		}
		return TokenPairResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(usuario.PasswordHash), []byte(req.Password)); err != nil {
		return TokenPairResponse{}, domain.ErrCredencialesInvalidas
	}

	return uc.generarParTokens(usuario)
}

func (uc *AuthUseCase) Refresh(ctx context.Context, req RefreshTokenRequest) (TokenPairResponse, error) {
	rawToken := strings.TrimSpace(req.RefreshToken)
	if rawToken == "" {
		return TokenPairResponse{}, domain.ErrNoAutorizado
	}

	claims, err := uc.parsearToken(rawToken)
	if err != nil || claims.TokenType != "refresh" {
		return TokenPairResponse{}, domain.ErrNoAutorizado
	}

	usuario, err := uc.repo.GetByUsername(ctx, claims.Username)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return TokenPairResponse{}, domain.ErrNoAutorizado
		}
		return TokenPairResponse{}, err
	}

	return uc.generarParTokens(usuario)
}

func (uc *AuthUseCase) ValidarAccessToken(rawToken string) (*TokenClaims, error) {
	claims, err := uc.parsearToken(rawToken)
	if err != nil || claims.TokenType != "access" {
		return nil, domain.ErrNoAutorizado
	}
	return claims, nil
}

func (uc *AuthUseCase) generarParTokens(u domain.Usuario) (TokenPairResponse, error) {
	ahora := time.Now().UTC()

	accessToken, err := uc.firmarToken(u, "access", ahora, accessTokenTTL)
	if err != nil {
		return TokenPairResponse{}, err
	}

	refreshToken, err := uc.firmarToken(u, "refresh", ahora, refreshTokenTTL)
	if err != nil {
		return TokenPairResponse{}, err
	}

	return TokenPairResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(accessTokenTTL.Seconds()),
		Usuario: UsuarioResponse{
			ID:       u.ID,
			Username: u.Username,
			Rol:      u.Rol,
			CreadoEn: u.CreadoEn,
		},
	}, nil
}

func (uc *AuthUseCase) firmarToken(u domain.Usuario, tokenType string, emitido time.Time, ttl time.Duration) (string, error) {
	claims := TokenClaims{
		UserID:    u.ID,
		Username:  u.Username,
		Rol:       u.Rol,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.Username,
			IssuedAt:  jwt.NewNumericDate(emitido),
			ExpiresAt: jwt.NewNumericDate(emitido.Add(ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	firmado, err := token.SignedString(uc.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("error firmando token JWT: %w", err)
	}
	return firmado, nil
}

func (uc *AuthUseCase) parsearToken(rawToken string) (*TokenClaims, error) {
	claims := &TokenClaims{}
	token, err := jwt.ParseWithClaims(rawToken, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok || t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, domain.ErrNoAutorizado
		}
		return uc.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return nil, domain.ErrNoAutorizado
	}
	return claims, nil
}
