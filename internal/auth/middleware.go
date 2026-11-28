package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"tulha-api/internal/infra"
)

// Chaves do gin.Context preenchidas por RequireAuth. items/shopping/events
// leem household_id daqui — nunca de um parâmetro de request.
const (
	CtxUserID      = "user_id"
	CtxHouseholdID = "household_id"
	CtxRole        = "role"
)

// RequireAuth exige um Bearer token válido e popula o contexto com os
// claims. Nenhuma rota de dados deve ficar acessível sem passar por aqui.
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			infra.Fail(c, http.StatusUnauthorized, "Autenticação necessária", nil)
			c.Abort()
			return
		}
		claims, err := ParseToken(parts[1])
		if err != nil {
			infra.Fail(c, http.StatusUnauthorized, "Token inválido ou expirado", err)
			c.Abort()
			return
		}
		c.Set(CtxUserID, claims.Subject)
		c.Set(CtxHouseholdID, claims.HouseholdID)
		c.Set(CtxRole, claims.Role)
		c.Next()
	}
}

// RequireHousehold exige que o token já tenha uma tulha associada. Deve vir
// depois de RequireAuth.
func RequireHousehold() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString(CtxHouseholdID) == "" {
			infra.Fail(c, http.StatusForbidden, "Você ainda não tem uma tulha", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireOwner exige que o papel do usuário na tulha seja owner. Deve vir
// depois de RequireAuth + RequireHousehold.
func RequireOwner() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString(CtxRole) != RoleOwner {
			infra.Fail(c, http.StatusForbidden, "Apenas o dono pode fazer isso", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}
