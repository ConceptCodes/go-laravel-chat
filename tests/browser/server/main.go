package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"

	"app/agent"
	"app/bootstrap"
	"app/database/factories"
	"app/models"
	"app/services"
)

func main() {
	if os.Getenv("APP_ENV") != "testing" || os.Getenv("DATABASE_URL") == "" {
		log.Fatal("browser tests require APP_ENV=testing and a dedicated DATABASE_URL")
	}

	var replies atomic.Int32
	options := bootstrap.Options()
	options.Services = laravel.BuildServices(func(env *config.Env, app *laravel.App) services.Services {
		fixture := services.New(env, app)
		fixture.Research = agent.New(agent.Config{
			SystemPrompt: "Browser test fixture.",
			Model: func(ctx context.Context, request agent.ModelRequest) (agent.Message, error) {
				if replies.Add(1) == 1 {
					if err := request.OnText("Partial browser test reply."); err != nil {
						return agent.Message{}, err
					}
					tick := time.NewTicker(500 * time.Millisecond)
					defer tick.Stop()
					for {
						select {
						case <-ctx.Done():
							return agent.Message{}, ctx.Err()
						case <-tick.C:
							if err := request.OnText(" "); err != nil {
								return agent.Message{}, err
							}
						}
					}
				}
				text := "Completed browser test reply."
				if err := request.OnText(text); err != nil {
					return agent.Message{}, err
				}
				return agent.Message{Role: "assistant", Content: text}, nil
			},
		})
		return fixture
	})

	app, err := laravel.New(options)
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()

	if _, err := factories.User.Create(app.Context(context.Background()), func(user *models.User) {
		user.Email = "browser@example.test"
	}); err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for _, command := range [][]string{{"queue:work", "database"}, {"reverb:start"}} {
		go func() {
			if err := app.Call(ctx, console.New(os.Stdin, os.Stdout, os.Stderr), command...); err != nil && ctx.Err() == nil {
				log.Fatal(err)
			}
		}()
	}

	listener, err := net.Listen("tcp", "127.0.0.1:8010")
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Handler: app, ReadHeaderTimeout: 5 * time.Second}
	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
