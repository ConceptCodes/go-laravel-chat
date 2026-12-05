package routes

import (
	"go.laravel.com/db"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
	"app/services/chatstore"
)

func Channels(channel *routing.Channels) {
	channel.Private("chat.{chat}", func(r *web.Request, user *models.User) (bool, error) {
		id, err := r.PathInt("chat")
		if err != nil {
			return false, nil
		}
		_, err = chatstore.Find(r, user.ID, id)
		if db.IsNotFound(err) {
			return false, nil
		}
		return err == nil, err
	})
}
