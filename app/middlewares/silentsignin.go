package middlewares

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/getfider/fider/app/models/dto"
	"github.com/getfider/fider/app/models/query"
	"github.com/getfider/fider/app/pkg/bus"
	"github.com/getfider/fider/app/pkg/web"
)

// SilentSignInAttemptTTL is how long to wait before another silent sign in attempt.
const SilentSignInAttemptTTL = 30 * time.Minute

// SilentSignInLegacySignedOut is the guard value older builds set on sign out for the whole browser
// session. It no longer blocks silent sign in; the next attempt overwrites it with the normal guard.
const SilentSignInLegacySignedOut = "signedout"

var nonBrowserRegex = regexp.MustCompile("(?i)(bot|crawl|spider|slurp|preview|facebookexternalhit|embedly|monitor|uptime|kuma|headless|lighthouse|pingdom|curl/|wget|python-|go-http-client|okhttp|java/|libwww|httpclient)")

// PrimaryOAuthProvider returns the provider when the only active sign in provider is a single
// custom OAuth provider (e.g. Tutorio), otherwise nil.
func PrimaryOAuthProvider(providers []*dto.OAuthProviderOption) *dto.OAuthProviderOption {
	enabled := make([]*dto.OAuthProviderOption, 0, len(providers))
	for _, p := range providers {
		if p != nil && p.IsEnabled {
			enabled = append(enabled, p)
		}
	}
	if len(enabled) == 1 && enabled[0].IsCustomProvider && enabled[0].Provider != "" {
		return enabled[0]
	}
	return nil
}

// SilentSignIn sends anonymous browser visitors once through the single custom OAuth provider with
// prompt=none. Users already signed in to the provider come back signed in; everybody else comes back
// to the same page as a guest (the OAuth callback just redirects when there is no code).
func SilentSignIn() web.MiddlewareFunc {
	return func(next web.HandlerFunc) web.HandlerFunc {
		return func(c *web.Context) error {
			if c.Request.Method != http.MethodGet || c.IsAuthenticated() || c.Tenant() == nil || c.IsAjax() {
				return next(c)
			}
			ua := c.Request.GetHeader("User-Agent")
			if ua == "" || c.Request.IsCrawler() || nonBrowserRegex.MatchString(ua) {
				return next(c)
			}
			if !strings.Contains(c.Request.GetHeader("Accept"), "text/html") {
				return next(c)
			}
			if guard, err := c.Request.Cookie(web.CookieSilentSignInName); err == nil && guard.Value != SilentSignInLegacySignedOut {
				return next(c)
			}

			providers := &query.ListActiveOAuthProviders{}
			if err := bus.Dispatch(c, providers); err != nil {
				return next(c)
			}
			provider := PrimaryOAuthProvider(providers.Result)
			if provider == nil {
				return next(c)
			}

			c.AddCookie(web.CookieSilentSignInName, "1", time.Now().Add(SilentSignInAttemptTTL))
			redirect := c.BaseURL() + c.Request.URL.RequestURI()
			return c.Redirect(fmt.Sprintf("/oauth/%s?silent=1&redirect=%s", url.PathEscape(provider.Provider), url.QueryEscape(redirect)))
		}
	}
}
