// Package driveauth authorizes read-only Google Drive access on iOS. Call from
// a worker goroutine: native calls wait for the main loop and possibly the user.
package driveauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const scope = "https://www.googleapis.com/auth/drive.readonly"

var (
	ErrCanceled = errors.New("authorization canceled")
	ErrAuth     = errors.New("authorization required")
	ErrOffline  = errors.New("cannot reach Google")
	ErrConfig   = errors.New("missing Drive OAuth configuration")
)

// Serialize account changes with refreshes. Only the refresh token persists.
var (
	busy    = make(chan struct{}, 1)
	access  string
	expires time.Time
)

func lock(ctx context.Context) error {
	select {
	case busy <- struct{}{}:
		if ctx.Err() == nil {
			return nil
		}
		unlock()
	case <-ctx.Done():
	}
	return ErrCanceled
}
func unlock() { <-busy }

func nonce() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

func authorization(id, redirect, state, verifier string) string {
	digest := sha256.Sum256([]byte(verifier))
	params := url.Values{"client_id": {id}, "redirect_uri": {redirect}, "response_type": {"code"}, "scope": {scope}, "state": {state}, "code_challenge_method": {"S256"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(digest[:])}, "access_type": {"offline"}, "prompt": {"consent select_account"}}
	return "https://accounts.google.com/o/oauth2/v2/auth?" + params.Encode()
}

func callback(raw, redirect, state string) (string, error) {
	base, query, ok := strings.Cut(raw, "?")
	q, err := url.ParseQuery(query)
	if !ok || base != redirect || strings.Contains(raw, "#") || err != nil || len(q["state"]) != 1 || q.Get("state") != state {
		return "", ErrAuth
	}
	if q.Has("error") {
		if q.Get("error") == "access_denied" {
			return "", ErrCanceled
		}
		return "", ErrAuth
	}
	if len(q["code"]) != 1 || q.Get("code") == "" {
		return "", ErrAuth
	}
	return q.Get("code"), nil
}

// Authorize starts a system authentication session for a user-initiated connection.
func Authorize(ctx context.Context) error {
	if err := lock(ctx); err != nil {
		return err
	}
	defer unlock()
	id, err := native(ctx, "client", "")
	if err != nil {
		return err
	}
	redirect := "com.googleusercontent.apps." + strings.TrimSuffix(id, ".apps.googleusercontent.com") + ":/oauth2redirect"
	verifier, state := nonce(), nonce()
	raw, err := native(ctx, "open", authorization(id, redirect, state, verifier))
	if err != nil {
		return err
	}
	code, err := callback(raw, redirect, state)
	if err != nil {
		return err
	}
	return exchange(ctx, url.Values{"client_id": {id}, "code": {code}, "code_verifier": {verifier}, "grant_type": {"authorization_code"}, "redirect_uri": {redirect}})
}

// Token silently obtains a bearer token, refreshing shortly before expiry.
func Token(ctx context.Context) (string, error) {
	if err := lock(ctx); err != nil {
		return "", err
	}
	defer unlock()
	if time.Until(expires) > time.Minute {
		return access, nil
	}
	id, err := native(ctx, "client", "")
	if err != nil {
		return "", err
	}
	refresh, err := native(ctx, "read", "")
	if err != nil {
		return "", err
	}
	if refresh == "" {
		return "", ErrAuth
	}
	if err := exchange(ctx, url.Values{"client_id": {id}, "refresh_token": {refresh}, "grant_type": {"refresh_token"}}); err != nil {
		return "", err
	}
	return access, nil
}

// Disconnect removes local credentials before requesting Google revocation.
// ErrOffline means the remote grant may remain active.
func Disconnect(ctx context.Context) error {
	if err := lock(ctx); err != nil {
		return err
	}
	defer unlock()
	access, expires = "", time.Time{}
	refresh, err := native(ctx, "read", "")
	if err != nil {
		return err
	}
	if _, err := native(ctx, "delete", ""); err != nil {
		return err
	}
	if refresh == "" {
		return nil
	}
	_, err = post(ctx, "revoke", url.Values{"token": {refresh}})
	return err
}

type response struct {
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
	Expires int    `json:"expires_in"`
	Scope   string `json:"scope"`
	Type    string `json:"token_type"`
	Error   string `json:"error"`
}

func exchange(ctx context.Context, form url.Values) error {
	start := time.Now()
	result, err := post(ctx, "token", form)
	if err != nil {
		if err == ErrAuth && result.Error == "invalid_grant" && form.Has("refresh_token") {
			access, expires = "", time.Time{}
			_, _ = native(ctx, "delete", "")
		}
		return err
	}
	if result.Access == "" || !strings.EqualFold(result.Type, "Bearer") || result.Expires <= 0 || (result.Scope != "" && result.Scope != scope) {
		return ErrAuth
	}
	if result.Refresh != "" {
		if _, err := native(ctx, "save", result.Refresh); err != nil {
			return err
		}
	} else if !form.Has("refresh_token") {
		return ErrAuth
	}
	access, expires = result.Access, start.Add(time.Duration(result.Expires)*time.Second)
	return nil
}

var client = &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func post(ctx context.Context, path string, form url.Values) (response, error) {
	var result response
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/"+path, strings.NewReader(form.Encode()))
	if err != nil {
		return result, ErrConfig
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return result, ErrCanceled
		}
		return result, ErrOffline
	}
	defer res.Body.Close()
	if res.StatusCode >= 500 || res.StatusCode == 429 || res.StatusCode == 408 {
		return result, ErrOffline
	}
	if path == "revoke" && res.StatusCode == 200 {
		return result, nil
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&result); err != nil {
		return response{}, ErrOffline
	}
	if result.Error == "invalid_client" || result.Error == "unauthorized_client" {
		return result, ErrConfig
	}
	if res.StatusCode != 200 || result.Error != "" {
		return result, ErrAuth
	}
	return result, nil
}
