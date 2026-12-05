package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"negden.website/commands"
	"negden.website/resources"
	"negden.website/routes"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes:   laravel.Routes{Bare: routes.Web},
		Views:    resources.Views,
		Commands: []laravel.Command{&commands.Export{}},
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.App.Name = "Negden"
			cfg.App.URL = "https://negden.github.io"
			cfg.Session.Driver = "memory"
			cfg.Tracing.Endpoint = ""
		},
	}
}
