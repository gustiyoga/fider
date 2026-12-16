package middlewares_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/getfider/fider/app/middlewares"
	"github.com/getfider/fider/app/models/dto"
	"github.com/getfider/fider/app/models/query"
	. "github.com/getfider/fider/app/pkg/assert"
	"github.com/getfider/fider/app/pkg/bus"
	"github.com/getfider/fider/app/pkg/mock"
	"github.com/getfider/fider/app/pkg/web"
)

const silentTestUA = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1"

func registerSingleTutorioProvider() {
	bus.AddHandler(func(ctx context.Context, q *query.ListActiveOAuthProviders) error {
		q.Result = []*dto.OAuthProviderOption{{Provider: "_tutorio", IsCustomProvider: true, IsEnabled: true}}
		return nil
	})
}

func silentServer() *mock.Server {
	server := mock.NewServer()
	// mock.NewServer registers an empty ListActiveOAuthProviders handler, so override it afterwards
	registerSingleTutorioProvider()
	server.Use(middlewares.SilentSignIn())
	return server.
		OnTenant(mock.DemoTenant).
		WithURL("http://demo.test.fider.io/").
		AddHeader("User-Agent", silentTestUA).
		AddHeader("Accept", "text/html,application/xhtml+xml")
}

func okHandler(c *web.Context) error { return c.Ok(web.Map{}) }

func TestSilentSignIn_GuestWithoutGuard_Redirects(t *testing.T) {
	RegisterT(t)

	code, response := silentServer().Execute(okHandler)
	Expect(code).Equals(http.StatusTemporaryRedirect)
	Expect(response.Header().Get("Location")).ContainsSubstring("/oauth/_tutorio?silent=1&redirect=")
	Expect(response.Header().Get("Set-Cookie")).ContainsSubstring(web.CookieSilentSignInName + "=1;")
}

func TestSilentSignIn_GuardCookie_NoRedirect(t *testing.T) {
	RegisterT(t)

	code, _ := silentServer().AddCookie(web.CookieSilentSignInName, "1").Execute(okHandler)
	Expect(code).Equals(http.StatusOK)
}

func TestSilentSignIn_LegacySignedOutCookie_IsIgnored(t *testing.T) {
	RegisterT(t)

	code, response := silentServer().AddCookie(web.CookieSilentSignInName, "signedout").Execute(okHandler)
	Expect(code).Equals(http.StatusTemporaryRedirect)
	Expect(response.Header().Get("Set-Cookie")).ContainsSubstring(web.CookieSilentSignInName + "=1;")
}

func TestSilentSignIn_AuthenticatedUser_NoRedirect(t *testing.T) {
	RegisterT(t)

	code, _ := silentServer().AsUser(mock.JonSnow).Execute(okHandler)
	Expect(code).Equals(http.StatusOK)
}
