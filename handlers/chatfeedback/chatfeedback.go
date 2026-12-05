package chatfeedback

import (
	"net/http"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/chatstore"
)

type feedbackInput struct {
	Rating string `json:"rating"`
}

func (input *feedbackInput) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.Rating, rule.Required, rule.In("up", "down", "clear")))
}

func Update(r *web.Request) *web.Response {
	chatID, err := r.PathInt("chat")
	if err != nil {
		return web.Fail(err)
	}
	messageIndex, err := r.PathInt("message")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := chatstore.Find(r, models.CurrentUser(r).ID, chatID); err != nil {
		return web.Fail(err)
	}
	input, err := r.Validate[feedbackInput]()
	if err != nil {
		return web.Fail(err)
	}
	state, err := chatstore.Load(r, chatID)
	if err != nil {
		return web.Fail(err)
	}
	if messageIndex < 0 || messageIndex >= int64(len(state.Messages)) {
		return web.Abort(http.StatusNotFound)
	}
	message := state.Messages[messageIndex]
	isReply := message.Role == "assistant" && len(message.ToolCalls) == 0
	if !isReply || strings.TrimSpace(message.Content) == "" {
		return web.Abort(http.StatusNotFound)
	}
	if err := chatstore.SetFeedback(r, chatID, messageIndex, input.Rating); err != nil {
		return web.Fail(err)
	}
	return web.JSON(struct{}{})
}
