package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.jetify.com/typeid/v2"
	"tulha-api/internal/infra"
)

const apiTokenPrefix = "tulha_"
const apiTokenRandomBytes = 20

type ApiToken struct {
	infra.TypeIDMixin
	UserID     string     `json:"-" gorm:"not null;index"`
	Name       string     `json:"name" gorm:"not null"`
	TokenHash  string     `json:"-" gorm:"not null;uniqueIndex"`
	LastUsedAt *time.Time `json:"last_used_at"`
	infra.TimestampMixin
}

func (ApiToken) TableName() string { return "api_tokens" }

func hashApiToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func generateApiToken() (string, error) {
	b := make([]byte, apiTokenRandomBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return apiTokenPrefix + hex.EncodeToString(b), nil
}

var lookupApiToken = func(tokenHash string) (ApiToken, error) {
	var t ApiToken
	err := infra.DB.First(&t, "token_hash = ?", tokenHash).Error
	return t, err
}

var touchApiToken = func(id string) {
	now := time.Now()
	infra.DB.Model(&ApiToken{}).Where("id = ?", id).Update("last_used_at", now)
}

type CreateApiTokenInput struct {
	Name string `json:"name"`
}

func (in *CreateApiTokenInput) Validate() error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return errors.New("name não pode ser vazio")
	}
	return nil
}

type ApiTokenOut struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

type CreateApiTokenOut struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Token     string    `json:"token"`
	CreatedAt time.Time `json:"created_at"`
}

func TokenRoutes(r *gin.RouterGroup) {
	r.POST("", RequireAuth(), CreateApiTokenService)
	r.GET("", RequireAuth(), ListApiTokensService)
	r.DELETE("/:id", RequireAuth(), DeleteApiTokenService)
}

func CreateApiTokenService(c *gin.Context) {
	userID := c.GetString(CtxUserID)
	var in CreateApiTokenInput
	if err := c.ShouldBindJSON(&in); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if err := in.Validate(); err != nil {
		infra.BadRequest(c, err)
		return
	}

	raw, err := generateApiToken()
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao gerar token", err)
		return
	}
	token := ApiToken{
		TypeIDMixin: infra.TypeIDMixin{ID: typeid.MustGenerate(infra.PrefixApiToken).String()},
		UserID:      userID,
		Name:        in.Name,
		TokenHash:   hashApiToken(raw),
	}
	if err := infra.DB.Create(&token).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao salvar token", err)
		return
	}
	infra.OK(c, http.StatusCreated, "Token criado com sucesso", CreateApiTokenOut{
		ID: token.ID, Name: token.Name, Token: raw, CreatedAt: token.CreatedAt,
	})
}

func ListApiTokensService(c *gin.Context) {
	userID := c.GetString(CtxUserID)
	var tokens []ApiToken
	if err := infra.DB.Where("user_id = ?", userID).Order("created_at asc").Find(&tokens).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao buscar tokens", err)
		return
	}
	out := make([]ApiTokenOut, 0, len(tokens))
	for _, t := range tokens {
		out = append(out, ApiTokenOut{ID: t.ID, Name: t.Name, CreatedAt: t.CreatedAt, LastUsedAt: t.LastUsedAt})
	}
	infra.OK(c, http.StatusOK, "Tokens encontrados", out)
}

func DeleteApiTokenService(c *gin.Context) {
	userID := c.GetString(CtxUserID)
	id := c.Param("id")
	res := infra.DB.Where("user_id = ? AND id = ?", userID, id).Delete(&ApiToken{})
	if res.Error != nil {
		infra.Fail(c, http.StatusInternalServerError, "Falha ao remover token", res.Error)
		return
	}
	if res.RowsAffected == 0 {
		infra.Fail(c, http.StatusNotFound, "Token não encontrado", nil)
		return
	}
	infra.OK(c, http.StatusOK, "Token removido", nil)
}
