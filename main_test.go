package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func TestOrigins(t *testing.T) {
	t.Setenv("CORS_ORIGIN", " http://localhost:3000 , , http://10.1.14.*:3000 ")
	got := origins()
	want := []string{"http://localhost:3000", "http://10.1.14.*:3000"}
	if len(got) != len(want) {
		t.Fatalf("origins = %v, quer %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("origins = %v, quer %v", got, want)
		}
	}
}

func TestCORSConfig(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("CORS_ORIGIN", "http://localhost:3000, http://10.1.14.*:3000")

	r := gin.New()
	r.Use(cors.New(corsConfig()))
	r.GET("/state", func(c *gin.Context) { c.Status(http.StatusOK) })

	cases := []struct {
		origin string
		want   int
	}{
		{"http://localhost:3000", http.StatusOK},
		{"http://10.1.14.172:3000", http.StatusOK}, // IP da rede, coberto pelo padrão
		{"http://10.1.15.1:3000", http.StatusForbidden},
		{"http://evil.example:3000", http.StatusForbidden},
		{"", http.StatusOK}, // requisição sem CORS
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/state", nil)
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("origin %q: status %d, quer %d", tc.origin, w.Code, tc.want)
			continue
		}
		if tc.want == http.StatusOK && tc.origin != "" && w.Header().Get("Access-Control-Allow-Origin") != tc.origin {
			t.Errorf("origin %q: Access-Control-Allow-Origin = %q", tc.origin, w.Header().Get("Access-Control-Allow-Origin"))
		}
	}
}

// Regressão: toda rota autenticada recebe o header Authorization, então o
// preflight precisa liberá-lo — senão o navegador bloqueia a chamada real
// antes dela sair (curl não reproduz isso, só um browser de verdade aplica
// CORS, por isso esse bug passou despercebido até ser testado num browser).
func TestCORSConfig_AllowsAuthorizationHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("CORS_ORIGIN", "http://localhost:3000")

	r := gin.New()
	r.Use(cors.New(corsConfig()))
	r.GET("/state", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodOptions, "/state", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "authorization")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	allowed := w.Header().Get("Access-Control-Allow-Headers")
	if !strings.Contains(strings.ToLower(allowed), "authorization") {
		t.Fatalf("Access-Control-Allow-Headers = %q, precisa incluir authorization (senão o navegador bloqueia toda chamada autenticada)", allowed)
	}
}
