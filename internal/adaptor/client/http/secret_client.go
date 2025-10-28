package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"gophKeeper/internal/domain"
	"gophKeeper/internal/port/client"
	"io"
	"net/http"
)

type SecretHTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewSecretHTTPClient(baseURL string) client.SecretClient {
	return &SecretHTTPClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

type CreateSecretRequest struct {
	Type domain.SecretType `json:"type"`
	Data interface{}       `json:"data"`
	Meta string            `json:"meta"`
}

type SecretResponse struct {
	ID        string            `json:"id"`
	Type      domain.SecretType `json:"type"`
	Data      interface{}       `json:"data"`
	Meta      string            `json:"meta"`
	Version   int               `json:"version"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
}

type ListSecretsResponse struct {
	Secrets []*domain.Secret `json:"secrets"`
}

func (c *SecretHTTPClient) CreateSecret(ctx context.Context, token string, secretType domain.SecretType, data interface{}, meta, encryptionKey string) (*domain.Secret, error) {
	reqBody := CreateSecretRequest{
		Type: secretType,
		Data: data,
		Meta: meta,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	fmt.Printf("🔧 DEBUG: Sending request to %s\n", c.baseURL+"/api/v1/secrets")
	fmt.Printf("🔧 DEBUG: Token: %s...\n", token[:20])
	fmt.Printf("🔧 DEBUG: Request body: %s\n", string(jsonData))

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/v1/secrets", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Encryption-Key", encryptionKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	fmt.Printf("🔧 DEBUG: Response status: %d\n", resp.StatusCode)

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("🔧 DEBUG: Response body: %s\n", string(body))

	if resp.StatusCode != http.StatusCreated {
		var errorResp struct {
			Error string `json:"error"`
		}
		if err := json.Unmarshal(body, &errorResp); err != nil {
			return nil, fmt.Errorf("create secret failed with status %d: %s", resp.StatusCode, string(body))
		}
		return nil, fmt.Errorf("create secret failed: %s", errorResp.Error)
	}

	var secretResp SecretResponse
	if err := json.Unmarshal(body, &secretResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	secret := &domain.Secret{
		ID:      secretResp.ID,
		Type:    secretResp.Type,
		Meta:    secretResp.Meta,
		Version: secretResp.Version,
	}

	return secret, nil
}

func (c *SecretHTTPClient) GetSecret(ctx context.Context, token, secretID, encryptionKey string) (*domain.Secret, interface{}, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/api/v1/secrets/"+secretID, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Encryption-Key", encryptionKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errorResp struct {
			Error string `json:"error"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&errorResp); err != nil {
			return nil, nil, fmt.Errorf("get secret failed with status %d", resp.StatusCode)
		}
		return nil, nil, fmt.Errorf("get secret failed: %s", errorResp.Error)
	}

	var secretResp SecretResponse
	if err := json.NewDecoder(resp.Body).Decode(&secretResp); err != nil {
		return nil, nil, fmt.Errorf("failed to decode response: %w", err)
	}

	secret := &domain.Secret{
		ID:      secretResp.ID,
		Type:    secretResp.Type,
		Meta:    secretResp.Meta,
		Version: secretResp.Version,
	}

	return secret, secretResp.Data, nil
}

func (c *SecretHTTPClient) ListSecrets(ctx context.Context, token string) ([]*domain.Secret, error) {
	if c.baseURL == "" {
		return nil, fmt.Errorf("baseURL is not set")
	}

	url := c.baseURL + "/api/v1/secrets"
	fmt.Printf("🔧 DEBUG: Request URL: %s\n", url)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	fmt.Printf("🔧 DEBUG: Response status: %d\n", resp.StatusCode)

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("🔧 DEBUG: Response body: %s\n", string(body))

	if resp.StatusCode != http.StatusOK {
		var errorResp struct {
			Error string `json:"error"`
		}
		if err := json.Unmarshal(body, &errorResp); err != nil {
			return nil, fmt.Errorf("list secrets failed with status %d: %s", resp.StatusCode, string(body))
		}
		return nil, fmt.Errorf("list secrets failed: %s", errorResp.Error)
	}

	var listResp ListSecretsResponse
	if err := json.Unmarshal(body, &listResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return listResp.Secrets, nil
}

func (c *SecretHTTPClient) UpdateSecret(ctx context.Context, token string, secret *domain.Secret, data interface{}, encryptionKey string) error {
	updateReq := CreateSecretRequest{
		Type: secret.Type,
		Data: data,
		Meta: secret.Meta,
	}

	jsonData, err := json.Marshal(updateReq)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	fmt.Printf("🔧 DEBUG: Sending update request to %s\n", c.baseURL+"/api/v1/secrets/"+secret.ID)
	fmt.Printf("🔧 DEBUG: Request body: %s\n", string(jsonData))

	req, err := http.NewRequestWithContext(ctx, "PUT", c.baseURL+"/api/v1/secrets/"+secret.ID, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Encryption-Key", encryptionKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	fmt.Printf("🔧 DEBUG: Response status: %d\n", resp.StatusCode)

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("🔧 DEBUG: Response body: %s\n", string(body))

	if resp.StatusCode != http.StatusNoContent {
		var errorResp struct {
			Error string `json:"error"`
		}
		if err := json.Unmarshal(body, &errorResp); err != nil {
			return fmt.Errorf("update secret failed with status %d: %s", resp.StatusCode, string(body))
		}
		return fmt.Errorf("update secret failed: %s", errorResp.Error)
	}

	return nil
}

func (c *SecretHTTPClient) DeleteSecret(ctx context.Context, token, secretID string) error {
	req, err := http.NewRequestWithContext(ctx, "DELETE", c.baseURL+"/api/v1/secrets/"+secretID, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		var errorResp struct {
			Error string `json:"error"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&errorResp); err != nil {
			return fmt.Errorf("delete secret failed with status %d", resp.StatusCode)
		}
		return fmt.Errorf("delete secret failed: %s", errorResp.Error)
	}

	return nil
}
