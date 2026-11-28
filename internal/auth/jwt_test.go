package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateAndParseToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-please-ignore-32chars!!")
	MustInitJWT()

	tok, err := GenerateToken("usr_123", "house_456", RoleOwner)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	claims, err := ParseToken(tok)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if claims.Subject != "usr_123" || claims.HouseholdID != "house_456" || claims.Role != RoleOwner {
		t.Fatalf("claims = %+v", claims)
	}
}

func TestGenerateToken_EmptyHousehold(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()

	tok, err := GenerateToken("usr_1", "", "")
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	claims, err := ParseToken(tok)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if claims.HouseholdID != "" || claims.Role != "" {
		t.Fatalf("claims = %+v, queria household/role vazios", claims)
	}
}

func TestParseToken_WrongSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "secret-a-needs-32-characters-min")
	MustInitJWT()
	tok, err := GenerateToken("usr_1", "", "")
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}

	t.Setenv("JWT_SECRET", "secret-b-needs-32-characters-min")
	MustInitJWT()
	if _, err := ParseToken(tok); err == nil {
		t.Fatal("token assinado com outro segredo deveria falhar")
	}
}

func TestParseToken_Expired(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "usr_1",
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-48 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(jwtSecret)
	if err != nil {
		t.Fatalf("SignedString: %v", err)
	}
	if _, err := ParseToken(signed); err == nil {
		t.Fatal("token expirado deveria falhar")
	}
}

func TestParseToken_Garbage(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()
	if _, err := ParseToken("not-a-jwt"); err == nil {
		t.Fatal("token malformado deveria falhar")
	}
	if _, err := ParseToken(""); err == nil {
		t.Fatal("token vazio deveria falhar")
	}
}

func TestParseToken_WrongAlgorithm(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-needs-32-chars-min!!")
	MustInitJWT()

	// "none" alg tampering: header diz alg=none, sem assinatura. ParseToken
	// deve rejeitar porque o método não é HMAC.
	claims := Claims{RegisteredClaims: jwt.RegisteredClaims{Subject: "usr_1"}}
	token := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	signed, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("SignedString: %v", err)
	}
	if _, err := ParseToken(signed); err == nil {
		t.Fatal("token com alg=none deveria ser rejeitado")
	}
}
