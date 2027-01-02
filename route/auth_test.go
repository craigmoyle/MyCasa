package route

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/IceWhaleTech/CasaOS-Common/external"
	"github.com/IceWhaleTech/CasaOS-Common/utils/jwt"
	"github.com/IceWhaleTech/CasaOS/pkg/config"
)

// Refresh tokens are signed with the same key as access tokens and live 7 days: no JWT check may accept one.
func TestRefreshTokenIsNotAnAccessToken(t *testing.T) {
	private, public, err := jwt.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	jwks, err := jwt.GenerateJwksJSON(public)
	if err != nil {
		t.Fatal(err)
	}
	users := httptest.NewServer(jwt.JWKSHandler(jwks))
	t.Cleanup(users.Close)

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, external.UserServiceAddressFilename), []byte(users.URL), 0o600); err != nil {
		t.Fatal(err)
	}
	prev := config.CommonInfo.RuntimePath
	config.CommonInfo.RuntimePath = dir
	t.Cleanup(func() { config.CommonInfo.RuntimePath = prev })

	access, err := jwt.GetAccessToken("u", private, 1)
	if err != nil {
		t.Fatal(err)
	}
	refresh, err := jwt.GetRefreshToken("u", private, 1)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	checks := []struct {
		name     string
		h        http.Handler
		url      string
		accepted int
	}{
		{"v1", InitV1Router(), "/v1/no-such-route?x=1", http.StatusNotFound},
		{"v2", InitV2Router(), V2APIPath + "/no-such-route?x=1", http.StatusBadRequest},
		{"v3 file", InitFile(), V3FilePath + "?path=" + url.QueryEscape(file), http.StatusOK},
	}
	for _, c := range checks {
		for _, tc := range []struct {
			name, token string
			want        int
		}{{"access", access, c.accepted}, {"refresh", refresh, http.StatusUnauthorized}} {
			t.Run(c.name+"/"+tc.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodGet, c.url+"&token="+tc.token, nil)
				req.RemoteAddr = "192.168.1.50:5000"
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				c.h.ServeHTTP(rec, req)
				if rec.Code != tc.want {
					t.Fatalf("want %d, got %d: %s", tc.want, rec.Code, rec.Body)
				}
			})
		}
	}
}
