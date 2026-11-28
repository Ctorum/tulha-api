package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", RequireAuth(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"user_id": c.GetString(CtxUserID)})
	})
	r.GET("/household-only", RequireAuth(), RequireHousehold(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	r.GET("/owner-only", RequireAuth(), RequireHousehold(), RequireOwner(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

func doGet(t *testing.T, r *gin.Engine, path, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	r.ServeHTTP(w, req)
	return w
}

func stubMembership(t *testing.T, m Membership, ok bool) {
	t.Helper()
	original := lookupMembership
	lookupMembership = func(userID string) (Membership, error) {
		if !ok {
			return Membership{}, gorm.ErrRecordNotFound
		}
		return m, nil
	}
	t.Cleanup(func() { lookupMembership = original })
}

func TestRequireAuth_NoHeader(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	w := doGet(t, setupTestRouter(), "/protected", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", w.Code)
	}
}

func TestRequireAuth_GarbageToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	w := doGet(t, setupTestRouter(), "/protected", "not-a-real-token")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", w.Code)
	}
}

func TestRequireAuth_ValidToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	stubMembership(t, Membership{}, false)
	tok, err := GenerateToken("usr_1", "", "")
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	w := doGet(t, setupTestRouter(), "/protected", tok)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200, body=%s", w.Code, w.Body.String())
	}
}

func TestRequireHousehold_NoHousehold(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	stubMembership(t, Membership{}, false)
	tok, _ := GenerateToken("usr_1", "", "")
	w := doGet(t, setupTestRouter(), "/household-only", tok)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, quer 403", w.Code)
	}
}

func TestRequireHousehold_WithHousehold(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	stubMembership(t, Membership{HouseholdID: "house_1", Role: RoleMember}, true)

	tok, _ := GenerateToken("usr_1", "", "")
	w := doGet(t, setupTestRouter(), "/household-only", tok)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200", w.Code)
	}
}

func TestRequireOwner_MemberBlocked(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	stubMembership(t, Membership{HouseholdID: "house_1", Role: RoleMember}, true)
	tok, _ := GenerateToken("usr_1", "house_1", RoleMember)
	w := doGet(t, setupTestRouter(), "/owner-only", tok)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, quer 403", w.Code)
	}
}

func TestRequireOwner_OwnerAllowed(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	stubMembership(t, Membership{HouseholdID: "house_1", Role: RoleOwner}, true)
	tok, _ := GenerateToken("usr_1", "house_1", RoleOwner)
	w := doGet(t, setupTestRouter(), "/owner-only", tok)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200", w.Code)
	}
}

func TestRequireAuth_TamperedToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	tok, _ := GenerateToken("usr_1", "house_1", RoleMember)
	tampered := tok[:len(tok)-4] + "AAAA"
	w := doGet(t, setupTestRouter(), "/protected", tampered)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", w.Code)
	}
}

func TestRequireAuth_HouseholdComesFromCurrentMembershipNotToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	stubMembership(t, Membership{HouseholdID: "house_B", Role: RoleMember}, true)
	tokForHouseA, _ := GenerateToken("usr_1", "house_A", RoleOwner)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	var seenHousehold, seenRole string
	r.GET("/whoami", RequireAuth(), func(c *gin.Context) {
		seenHousehold = c.GetString(CtxHouseholdID)
		seenRole = c.GetString(CtxRole)
		c.Status(http.StatusOK)
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/whoami?household_id=house_C", nil)
	req.Header.Set("Authorization", "Bearer "+tokForHouseA)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200", w.Code)
	}
	if seenHousehold != "house_B" {
		t.Fatalf("household_id no contexto = %q, quer house_B (a associação atual, não o claim house_A nem a query house_C)", seenHousehold)
	}
	if seenRole != RoleMember {
		t.Fatalf("role no contexto = %q, quer %q (o role atual, não o owner que o token antigo carregava)", seenRole, RoleMember)
	}
}

func TestRequireHousehold_RevokedMembershipLosesAccess(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	stubMembership(t, Membership{}, false)
	tok, _ := GenerateToken("usr_1", "house_1", RoleMember)
	w := doGet(t, setupTestRouter(), "/household-only", tok)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, quer 403 (associação removida deveria revogar o acesso mesmo com token válido)", w.Code)
	}
}
