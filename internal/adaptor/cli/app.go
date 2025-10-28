package cli

import (
	"context"
	"github.com/urfave/cli/v2"
	"gophKeeper/internal/useCases"
)

type App struct {
	authService   *useCases.ClientAuthService
	secretService *useCases.ClientSecretService
	cliApp        *cli.App
}

func NewApp(authService *useCases.ClientAuthService, secretService *useCases.ClientSecretService) *App {
	app := &App{
		authService:   authService,
		secretService: secretService,
	}

	cliApp := &cli.App{
		Name:  "gophkeeper",
		Usage: "Secure password and data manager",
		Commands: []*cli.Command{
			app.authCommands(),
			app.secretCommands(),
			app.versionCommand(),
		},
	}

	app.cliApp = cliApp
	return app
}

func (a *App) Run(ctx context.Context, args []string) error {
	return a.cliApp.RunContext(ctx, args)
}
