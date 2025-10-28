package cli

import (
	"fmt"
	"github.com/urfave/cli/v2"
)

func (a *App) authCommands() *cli.Command {
	return &cli.Command{
		Name:  "auth",
		Usage: "Authentication commands",
		Subcommands: []*cli.Command{
			{
				Name:  "register",
				Usage: "Register a new user",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "login",
						Usage:    "User login",
						Required: true,
					},
					&cli.StringFlag{
						Name:     "password",
						Usage:    "User password",
						Required: true,
					},
				},
				Action: a.register,
			},
			{
				Name:  "login",
				Usage: "Login user",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "login",
						Usage:    "User login",
						Required: true,
					},
					&cli.StringFlag{
						Name:     "password",
						Usage:    "User password",
						Required: true,
					},
				},
				Action: a.login,
			},
		},
	}
}

func (a *App) register(c *cli.Context) error {
	login := c.String("login")
	password := c.String("password")

	user, token, err := a.authService.Register(c.Context, login, password)
	if err != nil {
		return fmt.Errorf("registration failed: %w", err)
	}

	fmt.Printf("✅ Successfully registered user: %s\n", user.Login)
	fmt.Printf("🔑 Token: %s\n", token)
	fmt.Printf("💡 Save this token for future requests!\n")

	return nil
}

func (a *App) login(c *cli.Context) error {
	login := c.String("login")
	password := c.String("password")

	user, token, err := a.authService.Login(c.Context, login, password)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	fmt.Printf("✅ Successfully logged in as: %s\n", user.Login)
	fmt.Printf("🔑 Token: %s\n", token)
	fmt.Printf("💡 Save this token for future requests!\n")

	return nil
}
