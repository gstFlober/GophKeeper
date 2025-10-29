package cli

import (
	"encoding/json"
	"fmt"
	"github.com/urfave/cli/v2"
	client "gophKeeper/internal/adaptor/client/http"
	"gophKeeper/internal/domain"
	"gophKeeper/internal/useCases"
)

func (a *App) secretCommands() *cli.Command {
	return &cli.Command{
		Name:  "secret",
		Usage: "Manage secrets",
		Subcommands: []*cli.Command{
			{
				Name:  "create",
				Usage: "Create a new secret",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "type",
						Usage:    "Secret type (login_password, text, binary, bank_card)",
						Required: true,
					},
					&cli.StringFlag{
						Name:     "data",
						Usage:    "Secret data as JSON",
						Required: true,
					},
					&cli.StringFlag{
						Name:  "meta",
						Usage: "Secret metadata",
					},
					&cli.StringFlag{
						Name:     "token",
						Usage:    "Authentication token",
						Required: true,
					},
					&cli.StringFlag{
						Name:     "key",
						Usage:    "Encryption key",
						Required: true,
					},
					&cli.StringFlag{
						Name:  "server",
						Usage: "Server address",
						Value: "http://localhost:8080",
					},
				},
				Action: a.createSecret,
			},
			{
				Name:  "list",
				Usage: "List all secrets",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "token",
						Usage:    "Authentication token",
						Required: true,
					},
					&cli.StringFlag{
						Name:  "server",
						Usage: "Server address",
						Value: "http://localhost:8080",
					},
				},
				Action: a.listSecrets,
			},
			{
				Name:  "get",
				Usage: "Get secret by ID",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "id",
						Usage:    "Secret ID",
						Required: true,
					},
					&cli.StringFlag{
						Name:     "token",
						Usage:    "Authentication token",
						Required: true,
					},
					&cli.StringFlag{
						Name:     "key",
						Usage:    "Encryption key",
						Required: true,
					},
					&cli.StringFlag{
						Name:  "server",
						Usage: "Server address",
						Value: "http://localhost:8080",
					},
				},
				Action: a.getSecret,
			},
			{
				Name:  "update",
				Usage: "Update a secret",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:     "id",
						Usage:    "Secret ID to update",
						Required: true,
					},
					&cli.StringFlag{
						Name:  "type",
						Usage: "New secret type (login_password, text, binary, bank_card)",
					},
					&cli.StringFlag{
						Name:  "data",
						Usage: "New secret data as JSON",
					},
					&cli.StringFlag{
						Name:  "meta",
						Usage: "New secret metadata",
					},
					&cli.StringFlag{
						Name:     "token",
						Usage:    "Authentication token",
						Required: true,
					},
					&cli.StringFlag{
						Name:     "key",
						Usage:    "Encryption key",
						Required: true,
					},
					&cli.StringFlag{
						Name:  "server",
						Usage: "Server address",
						Value: "http://localhost:8080",
					},
				},
				Action: a.updateSecret,
			},
		},
	}
}
func (a *App) updateSecret(c *cli.Context) error {
	secretID := c.String("id")
	secretTypeStr := c.String("type")
	dataJSON := c.String("data")
	newMeta := c.String("meta")
	token := c.String("token")
	encryptionKey := c.String("key")
	server := c.String("server")

	fmt.Printf("🔧 Using server: %s\n", server)
	fmt.Printf("📝 Updating secret: %s\n", secretID)

	secretClient := client.NewSecretHTTPClient(server)
	secretService := useCases.NewClientSecretService(secretClient)

	currentSecret, currentData, err := secretService.GetSecret(c.Context, token, secretID, encryptionKey)
	if err != nil {
		return fmt.Errorf("failed to get current secret: %w", err)
	}

	fmt.Printf("✅ Current secret loaded\n")
	fmt.Printf("   Type: %v, Meta: %s\n", currentSecret.Type, currentSecret.Meta)

	var newData interface{}
	var newSecretType domain.SecretType = currentSecret.Type

	if secretTypeStr != "" {
		newSecretType, err = parseSecretType(secretTypeStr)
		if err != nil {
			return err
		}
	}

	if dataJSON != "" {
		switch newSecretType {
		case domain.LoginPassword:
			var loginPass domain.LoginPasswordData
			if err := json.Unmarshal([]byte(dataJSON), &loginPass); err != nil {
				return fmt.Errorf("invalid login/password data: %w", err)
			}
			newData = loginPass
		case domain.TextData:
			var text string
			if err := json.Unmarshal([]byte(dataJSON), &text); err != nil {
				return fmt.Errorf("invalid text data: %w", err)
			}
			newData = text
		case domain.BankCard:
			var card domain.BankCardData
			if err := json.Unmarshal([]byte(dataJSON), &card); err != nil {
				return fmt.Errorf("invalid bank card data: %w", err)
			}
			newData = card
		case domain.BinaryData:
			newData = dataJSON
		default:
			return fmt.Errorf("unsupported secret type: %s", secretTypeStr)
		}
	} else {
		newData = currentData
	}

	if newMeta == "" {
		newMeta = currentSecret.Meta
	}

	err = secretService.UpdateSecret(c.Context, token, currentSecret, newData, encryptionKey)
	if err != nil {
		return fmt.Errorf("failed to update secret: %w", err)
	}

	fmt.Printf("✅ Secret updated successfully\n")
	fmt.Printf("📝 ID: %s\n", currentSecret.ID)
	fmt.Printf("🔒 Type: %v\n", newSecretType)
	fmt.Printf("🏷️  Meta: %s\n", newMeta)

	return nil
}
func (a *App) createSecret(c *cli.Context) error {
	secretTypeStr := c.String("type")
	dataJSON := c.String("data")
	meta := c.String("meta")
	token := c.String("token")
	encryptionKey := c.String("key")
	server := c.String("server")

	fmt.Printf("🔧 Using server: %s\n", server)

	secretType, err := parseSecretType(secretTypeStr)
	if err != nil {
		return err
	}

	var data interface{}
	switch secretType {
	case domain.LoginPassword:
		var loginPass domain.LoginPasswordData
		if err := json.Unmarshal([]byte(dataJSON), &loginPass); err != nil {
			return fmt.Errorf("invalid login/password data: %w", err)
		}
		data = loginPass
	case domain.TextData:
		var text string
		if err := json.Unmarshal([]byte(dataJSON), &text); err != nil {
			return fmt.Errorf("invalid text data: %w", err)
		}
		data = text
	case domain.BankCard:
		var card domain.BankCardData
		if err := json.Unmarshal([]byte(dataJSON), &card); err != nil {
			return fmt.Errorf("invalid bank card data: %w", err)
		}
		data = card
	case domain.BinaryData:
		data = dataJSON
	default:
		return fmt.Errorf("unsupported secret type: %s", secretTypeStr)
	}

	secretClient := client.NewSecretHTTPClient(server)
	secretService := useCases.NewClientSecretService(secretClient)

	secret, err := secretService.CreateSecret(c.Context, token, secretType, data, meta, encryptionKey)
	if err != nil {
		return fmt.Errorf("failed to create secret: %w", err)
	}

	fmt.Printf("✅ Successfully created secret\n")
	fmt.Printf("📝 ID: %s\n", secret.ID)
	fmt.Printf("🔒 Type: %v\n", secret.Type)
	fmt.Printf("🏷️  Meta: %s\n", secret.Meta)
	return nil
}
func (a *App) listSecrets(c *cli.Context) error {
	token := c.String("token")
	server := c.String("server")

	fmt.Printf("🔧 Using server: %s\n", server)

	secretClient := client.NewSecretHTTPClient(server)
	secretService := useCases.NewClientSecretService(secretClient)

	secrets, err := secretService.ListSecrets(c.Context, token)
	if err != nil {
		return fmt.Errorf("failed to list secrets: %w", err)
	}

	fmt.Printf("📋 Found %d secrets:\n", len(secrets))
	for i, secret := range secrets {
		fmt.Printf("\n%d.\n", i+1)
		fmt.Printf("   📝 ID: %s\n", secret.ID)
		fmt.Printf("   🔒 Type: %v\n", secret.Type)
		fmt.Printf("   🏷️  Meta: %s\n", secret.Meta)
		fmt.Printf("   📅 Created: %s\n", secret.CreatedAt.Format("2006-01-02 15:04:05"))
		fmt.Printf("   🔄 Updated: %s\n", secret.UpdatedAt.Format("2006-01-02 15:04:05"))
		fmt.Printf("   🔢 Version: %d\n", secret.Version)
	}
	return nil
}
func (a *App) getSecret(c *cli.Context) error {
	secretID := c.String("id")
	token := c.String("token")
	encryptionKey := c.String("key")
	server := c.String("server")

	fmt.Printf("🔧 Using server: %s\n", server)

	secretClient := client.NewSecretHTTPClient(server)
	secretService := useCases.NewClientSecretService(secretClient)

	secret, data, err := secretService.GetSecret(c.Context, token, secretID, encryptionKey)
	if err != nil {
		return fmt.Errorf("failed to get secret: %w", err)
	}

	dataJSON, _ := json.MarshalIndent(data, "", "  ")
	fmt.Printf("✅ Secret retrieved successfully\n")
	fmt.Printf("📝 ID: %s\n", secret.ID)
	fmt.Printf("🔒 Type: %v\n", secret.Type)
	fmt.Printf("🏷️  Meta: %s\n", secret.Meta)
	fmt.Printf("📅 Created: %s\n", secret.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("🔄 Updated: %s\n", secret.UpdatedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("🔢 Version: %d\n", secret.Version)
	fmt.Printf("📊 Data:\n%s\n", string(dataJSON))
	return nil
}
func parseSecretType(typeStr string) (domain.SecretType, error) {
	switch typeStr {
	case "login_password":
		return domain.LoginPassword, nil
	case "text":
		return domain.TextData, nil
	case "binary":
		return domain.BinaryData, nil
	case "bank_card":
		return domain.BankCard, nil
	default:
		return 0, fmt.Errorf("unknown secret type: %s", typeStr)
	}
}
