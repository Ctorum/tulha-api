package auth

import (
	"net/http"
	"testing"

	"gorm.io/gorm"
)

func stubApiToken(t *testing.T, tok ApiToken, ok bool) {
	t.Helper()
	original := lookupApiToken
	lookupApiToken = func(tokenHash string) (ApiToken, error) {
		if !ok {
			return ApiToken{}, gorm.ErrRecordNotFound
		}
		return tok, nil
	}
	t.Cleanup(func() { lookupApiToken = original })

	originalTouch := touchApiToken
	touchApiToken = func(id string) {}
	t.Cleanup(func() { touchApiToken = originalTouch })
}

func TestRequireAuth_ValidApiToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	stubApiToken(t, ApiToken{UserID: "usr_1"}, true)
	stubMembership(t, Membership{HouseholdID: "house_1", Role: RoleMember}, true)

	w := doGet(t, setupTestRouter(), "/household-only", apiTokenPrefix+"deadbeef")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, quer 200, body=%s", w.Code, w.Body.String())
	}
}

func TestRequireAuth_RevokedApiTokenLosesAccess(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	stubApiToken(t, ApiToken{}, false)

	w := doGet(t, setupTestRouter(), "/protected", apiTokenPrefix+"deadbeef")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401 (token revogado não deveria autenticar)", w.Code)
	}
}

func TestRequireAuth_GarbageApiTokenShaped(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	stubApiToken(t, ApiToken{}, false)

	w := doGet(t, setupTestRouter(), "/protected", apiTokenPrefix+"nao-existe")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", w.Code)
	}
}

func TestHashApiToken_Deterministic(t *testing.T) {
	a := hashApiToken("tulha_abc")
	b := hashApiToken("tulha_abc")
	if a != b {
		t.Fatal("mesmo token deveria gerar o mesmo hash")
	}
	if a == "tulha_abc" {
		t.Fatal("o hash não pode ser o próprio token")
	}
}

func TestGenerateApiToken_HasPrefixAndIsRandom(t *testing.T) {
	a, err := generateApiToken()
	if err != nil {
		t.Fatalf("generateApiToken: %v", err)
	}
	b, _ := generateApiToken()
	if a == b {
		t.Fatal("dois tokens gerados não podem ser iguais")
	}
	if len(a) <= len(apiTokenPrefix) || a[:len(apiTokenPrefix)] != apiTokenPrefix {
		t.Fatalf("token = %q, deveria começar com %q", a, apiTokenPrefix)
	}
}
