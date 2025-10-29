package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"gophKeeper/internal/domain"
	"gophKeeper/internal/port/client"
	"net/http"
)

type AuthHTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewAuthHTTPClient(baseURL string) client.AuthClient {
	return &AuthHTTPClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

type RegisterRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string       `json:"token"`
	User  *domain.User `json:"user"`
}

func (c *AuthHTTPClient) Register(ctx context.Context, login, password string) (*domain.User, string, error) {
	reqBody := RegisterRequest{
		Login:    login,
		Password: password,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/v1/register", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		var errorResp struct {
			Error string `json:"error"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&errorResp); err != nil {
			return nil, "", fmt.Errorf("registration failed with status %d", resp.StatusCode)
		}
		return nil, "", fmt.Errorf("registration failed: %s", errorResp.Error)
	}

	var authResp AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		return nil, "", fmt.Errorf("failed to decode response: %w", err)
	}

	return authResp.User, authResp.Token, nil
}

func (c *AuthHTTPClient) Login(ctx context.Context, login, password string) (*domain.User, string, error) {
	reqBody := LoginRequest{
		Login:    login,
		Password: password,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/v1/login", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errorResp struct {
			Error string `json:"error"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&errorResp); err != nil {
			return nil, "", fmt.Errorf("login failed with status %d", resp.StatusCode)
		}
		return nil, "", fmt.Errorf("login failed: %s", errorResp.Error)
	}

	var authResp AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		return nil, "", fmt.Errorf("failed to decode response: %w", err)
	}

	return authResp.User, authResp.Token, nil
}

func (c *AuthHTTPClient) ValidateToken(ctx context.Context, token string) (string, error) {
	return "", fmt.Errorf("not implemented - validation happens automatically with API calls")
}
