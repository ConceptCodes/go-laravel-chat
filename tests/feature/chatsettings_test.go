package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestChatSettingsAreSavedForTheSignedInUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.Put("/chat/settings", nil).AssertRedirect("/login")

	client.From("/login").Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertAuthenticatedAs(&user)
	client.Get("/chat").AssertProp("enterToSend", true)
	client.From("/chat").Put("/chat/settings", nil).AssertRedirectBackWithErrors("enter_to_send")
	client.Put("/chat/settings", url.Values{
		"enter_to_send": {"false"},
		"user_id":       {strconv.FormatInt(other.ID, 10)},
	}).AssertRedirect("/chat").AssertProp("enterToSend", false)

	client.Get("/chat").AssertProp("enterToSend", false)
	client.AssertDatabaseHas("users", map[string]any{"id": other.ID, "enter_to_send": true})
	client.Put("/chat/settings", url.Values{
		"enter_to_send": {"true"},
	}).AssertRedirect("/chat").AssertProp("enterToSend", true)
}
