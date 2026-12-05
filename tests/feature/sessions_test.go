package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestSignInAndSignOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/chat?from=welcome").
		AssertRedirect("/login").
		AssertInertia("Auth/Login")

	client.From("/login").Post("/login", url.Values{
		"email":    {strings.ToUpper(user.Email)},
		"password": {"password"},
	}).
		AssertRedirect("/chat?from=welcome").
		AssertAuthenticatedAs(&user).
		AssertInertia("Chat").
		AssertProp("email", user.Email)

	client.Get("/login").AssertRedirect("/chat")

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
	client.Get("/chat").AssertRedirect("/login")
}

func TestSignInRejectsInvalidCredentials(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for _, email := range []string{user.Email, "unknown@example.com"} {
		client.From("/login").Post("/login", url.Values{
			"email":    {email},
			"password": {"wrong-password"},
		}).
			AssertRedirectBackWithErrors("email").
			AssertSee("These credentials do not match our records.").
			AssertGuest()
	}

	client.From("/login").Post("/login", nil).
		AssertRedirectBackWithErrors("email", "password").
		AssertGuest()
}

func TestSignInLimitsRepeatedFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.From("/login").Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"wrong-password"},
		}).AssertRedirectBackWithErrors("email")
	}

	client.From("/login").Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).
		AssertRedirectBackWithErrors("email").
		AssertSee("Too many sign-in attempts. Try again shortly.").
		AssertGuest()
}

func TestPublicRegistrationIsUnavailable(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").AssertNotFound()
	client.Post("/register", nil).AssertNotFound()
}
