package driveauth

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestPKCE(t *testing.T) {
	// RFC 7636 Appendix B.
	u, err := url.Parse(authorization("id", "app:/oauth2redirect", "state", "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("scope") != "https://www.googleapis.com/auth/drive.readonly" || q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") != "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM" || q.Has("code_verifier") || q.Has("client_secret") {
		t.Fatal("unexpected authorization parameters")
	}
}

func TestCallback(t *testing.T) {
	const redirect = "app:/oauth2redirect"
	for _, tc := range []struct {
		raw, code string
		err       error
	}{
		{redirect + "?state=a&code=b%2Bc", "b+c", nil},
		{redirect + "?state=a&error=access_denied", "", ErrCanceled},
		{redirect + "?state=b&code=c", "", ErrAuth},
		{redirect + "?state=a&state=b&code=c", "", ErrAuth},
		{redirect + "?state=a&code=c&code=d", "", ErrAuth},
		{redirect + "?state=a", "", ErrAuth},
		{"app://elsewhere/oauth2redirect?state=a&code=c", "", ErrAuth},
	} {
		if code, err := callback(tc.raw, redirect, "a"); code != tc.code || err != tc.err {
			t.Errorf("%s: unexpected callback result", tc.raw)
		}
	}
}

type tokenEndpoint struct {
	status int
	body   string
}

func (e tokenEndpoint) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method != "POST" || req.URL.String() != "https://oauth2.googleapis.com/token" || req.FormValue("refresh_token") != "test" || req.FormValue("client_secret") != "" {
		return nil, ErrConfig
	}
	return &http.Response{StatusCode: e.status, Body: io.NopCloser(strings.NewReader(e.body))}, nil
}

func TestRefresh(t *testing.T) {
	old := client.Transport
	defer func() { client.Transport = old; access, expires = "", time.Time{} }()
	form := url.Values{"refresh_token": {"test"}, "grant_type": {"refresh_token"}}
	for _, tc := range []struct {
		endpoint tokenEndpoint
		want     error
	}{
		{tokenEndpoint{503, ""}, ErrOffline},
		{tokenEndpoint{400, `{"error":"invalid_client"}`}, ErrConfig},
		{tokenEndpoint{200, `{"token_type":"Bearer","scope":"other","access_token":"example","expires_in":3600}`}, ErrAuth},
		{tokenEndpoint{200, `{"token_type":"Bearer","access_token":"example","expires_in":3600}`}, nil},
	} {
		client.Transport = tc.endpoint
		if got := exchange(t.Context(), form); got != tc.want {
			t.Fatalf("refresh: got %v, want %v", got, tc.want)
		}
	}
	if token, err := Token(t.Context()); err != nil || token != "example" {
		t.Fatal("refresh was not cached")
	}
}
