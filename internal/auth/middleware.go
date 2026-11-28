package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"tulha-api/internal/infra"
)

const (
	CtxUserID      = "user_id"
	CtxHouseholdID = "household_id"
	CtxRole        = "role"
)

var lookupMembership = func(userID string) (Membership, error) {
	var m Membership
	err := infra.DB.First(&m, "user_id = ?", userID).Error
	return m, err
}

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			infra.Fail(c, http.StatusUnauthorized, "Autenticação necessária", nil)
			c.Abort()
			return
		}

		var userID string
		if strings.HasPrefix(parts[1], apiTokenPrefix) {
			token, err := lookupApiToken(hashApiToken(parts[1]))
			if err != nil {
				infra.Fail(c, http.StatusUnauthorized, "Token inválido ou expirado", err)
				c.Abort()
				return
			}
			userID = token.UserID
			touchApiToken(token.ID)
		} else {
			claims, err := ParseToken(parts[1])
			if err != nil {
				infra.Fail(c, http.StatusUnauthorized, "Token inválido ou expirado", err)
				c.Abort()
				return
			}
			userID = claims.Subject
		}
		c.Set(CtxUserID, userID)

		if m, err := lookupMembership(userID); err == nil {
			c.Set(CtxHouseholdID, m.HouseholdID)
			c.Set(CtxRole, m.Role)
		} else {
			c.Set(CtxHouseholdID, "")
			c.Set(CtxRole, "")
		}
		c.Next()
	}
}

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
