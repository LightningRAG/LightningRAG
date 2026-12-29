package oauth

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"golang.org/x/oauth2"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestGoogleFetchProfileIgnoresUnverifiedEmail(t *testing.T) {
	prev := HTTPClient
	t.Cleanup(func() { HTTPClient = prev })

	HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return jsonResponse(200, `{"id":"g-1","email":"spoof@acme.com","verified_email":false,"name":"Spoof"}`), nil
		}),
	}
	prof, err := (googleProvider{}).FetchProfile(context.Background(), &oauth2.Token{AccessToken: "tok"}, RuntimeConfig{})
	if err != nil {
		t.Fatalf("FetchProfile error: %v", err)
	}
	if prof.Email != "" {
		t.Fatalf("expected unverified Google email to be ignored, got %q", prof.Email)
	}

	HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return jsonResponse(200, `{"id":"g-2","email":"ok@acme.com","verified_email":true,"name":"OK"}`), nil
		}),
	}
	prof, err = (googleProvider{}).FetchProfile(context.Background(), &oauth2.Token{AccessToken: "tok"}, RuntimeConfig{})
	if err != nil {
		t.Fatalf("FetchProfile error: %v", err)
	}
	if prof.Email != "ok@acme.com" {
		t.Fatalf("expected verified Google email ok@acme.com, got %q", prof.Email)
	}
}

func TestGitHubFetchProfilePrefersVerifiedPrimaryEmail(t *testing.T) {
	prev := HTTPClient
	t.Cleanup(func() { HTTPClient = prev })

	HTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			switch req.URL.Path {
			case "/user":
				return jsonResponse(200, `{"id":42,"login":"alice","name":"Alice","email":"public@other.com"}`), nil
			case "/user/emails":
				return jsonResponse(200, `[
					{"email":"unverified@acme.com","primary":true,"verified":false},
					{"email":"verified@acme.com","primary":false,"verified":true}
				]`), nil
			default:
				return jsonResponse(404, `{}`), nil
			}
		}),
	}
	prof, err := (githubProvider{}).FetchProfile(context.Background(), &oauth2.Token{AccessToken: "tok"}, RuntimeConfig{})
	if err != nil {
		t.Fatalf("FetchProfile error: %v", err)
	}
	if prof.Email != "verified@acme.com" {
		t.Fatalf("expected verified GitHub email verified@acme.com, got %q", prof.Email)
	}
}
