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

// stubMembership faz lookupMembership responder como se o banco tivesse essa
// associação (ou nenhuma, se ok=false), e devolve a implementação original no
// fim do teste. RequireAuth nunca é testado contra um banco de verdade aqui —
// só contra o que lookupMembership diz que é a associação atual.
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
	// O token nem precisa carregar household/role — RequireAuth ignora os
	// claims e usa só o que lookupMembership (o banco, em produção) disser.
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

// Prova central do requisito de segurança: a assinatura é verificada de
// verdade, não só decodificada — um token com a assinatura adulterada nunca
// passa, mesmo que o payload pareça válido.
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

// Segunda prova central: household_id/role vêm da associação atual (banco),
// nunca do claim do token nem de um parâmetro da request. Um token emitido
// para house_A, mas cuja associação no banco já mudou para house_B (ex: saiu
// de uma tulha e entrou em outra depois do token ter sido emitido), deve
// valer house_B — e tentar injetar house_C pela query string não deve ter
// efeito nenhum.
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

// Um membro removido (associação apagada do banco) perde o acesso mesmo com
// um token ainda não expirado — é exatamente o cenário que motivou trocar a
// fonte de household_id/role do claim pra uma consulta sempre fresca.
func TestRequireHousehold_RevokedMembershipLosesAccess(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	stubMembership(t, Membership{}, false) // membro já foi removido
	tok, _ := GenerateToken("usr_1", "house_1", RoleMember)
	w := doGet(t, setupTestRouter(), "/household-only", tok)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, quer 403 (associação removida deveria revogar o acesso mesmo com token válido)", w.Code)
	}
}
