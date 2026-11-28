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

// lookupMembership busca a associação atual do usuário. Var (não função) só
// para que os testes possam trocá-la por um stub em vez de precisar de um
// banco real — a produção sempre usa a implementação abaixo.
var lookupMembership = func(userID string) (Membership, error) {
	var m Membership
	err := infra.DB.First(&m, "user_id = ?", userID).Error
	return m, err
}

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

		// household_id/role do token podem estar desatualizados (membro
		// removido ou tulha excluída depois de emitido, token ainda não
		// expirou) — a autorização sempre confere a associação atual no
		// banco, nunca confia só no claim.
		if m, err := lookupMembership(claims.Subject); err == nil {
			c.Set(CtxHouseholdID, m.HouseholdID)
			c.Set(CtxRole, m.Role)
		} else {
			c.Set(CtxHouseholdID, "")
			c.Set(CtxRole, "")
		}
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
