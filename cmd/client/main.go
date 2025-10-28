package main

import (
	"context"
	"gophKeeper/internal/adaptor/cli"
	client "gophKeeper/internal/adaptor/client/http"
	"gophKeeper/internal/useCases"
	"log"
	"os"
)

func main() {
	baseURL := "http://localhost:8080"

	authClient := client.NewAuthHTTPClient(baseURL)
	secretClient := client.NewSecretHTTPClient(baseURL)

	authService := useCases.NewClientAuthService(authClient)
	secretService := useCases.NewClientSecretService(secretClient)

	cliApp := cli.NewApp(authService, secretService)

	ctx := context.Background()
	if err := cliApp.Run(ctx, os.Args); err != nil {
		log.Fatal(err)
	}
}
