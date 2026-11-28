package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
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

func TestRequireAuth_NoHeader(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	MustInitJWT()
	w := doGet(t, setupTestRouter(), "/protected", "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", w.Code)
	}
}

func TestRequireAuth_GarbageToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	MustInitJWT()
	w := doGet(t, setupTestRouter(), "/protected", "not-a-real-token")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", w.Code)
	}
}

func TestRequireAuth_ValidToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	MustInitJWT()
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
	t.Setenv("JWT_SECRET", "test-secret")
	MustInitJWT()
	tok, _ := GenerateToken("usr_1", "", "")
	w := doGet(t, setupTestRouter(), "/household-only", tok)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, quer 403", w.Code)
	}
}

func TestRequireHousehold_WithHousehold(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	MustInitJWT()
	tok, _ := GenerateToken("usr_1", "house_1", RoleMember)
	w := doGet(t, setupTestRouter(), "/household-only", tok)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200", w.Code)
	}
}

func TestRequireOwner_MemberBlocked(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	MustInitJWT()
	tok, _ := GenerateToken("usr_1", "house_1", RoleMember)
	w := doGet(t, setupTestRouter(), "/owner-only", tok)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, quer 403", w.Code)
	}
}

func TestRequireOwner_OwnerAllowed(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	MustInitJWT()
	tok, _ := GenerateToken("usr_1", "house_1", RoleOwner)
	w := doGet(t, setupTestRouter(), "/owner-only", tok)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200", w.Code)
	}
}

// Prova central do requisito de segurança: um token válido para a tulha A
// não abre rotas protegidas por household de outra forma que não seja o
// household_id embutido nele mesmo — não há como "pedir" outro household_id
// pela request (não existe parâmetro pra isso em nenhum handler).
func TestRequireAuth_TamperedToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	MustInitJWT()
	tok, _ := GenerateToken("usr_1", "house_1", RoleMember)
	tampered := tok[:len(tok)-4] + "AAAA"
	w := doGet(t, setupTestRouter(), "/protected", tampered)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", w.Code)
	}
}

func TestRequireAuth_SetsHouseholdFromTokenOnly(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	MustInitJWT()
	tokA, _ := GenerateToken("usr_1", "house_A", RoleMember)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	var seen string
	r.GET("/whoami", RequireAuth(), func(c *gin.Context) {
		seen = c.GetString(CtxHouseholdID)
		c.Status(http.StatusOK)
	})
	w := httptest.NewRecorder()
	// Tenta injetar um household_id diferente via query string: o
	// middleware deve ignorá-lo completamente e usar só o claim do token.
	req := httptest.NewRequest(http.MethodGet, "/whoami?household_id=house_B", nil)
	req.Header.Set("Authorization", "Bearer "+tokA)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200", w.Code)
	}
	if seen != "house_A" {
		t.Fatalf("household_id no contexto = %q, quer house_A (nunca deveria aceitar house_B da query)", seen)
	}
}
