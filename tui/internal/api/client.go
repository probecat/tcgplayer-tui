package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/user/tcgplayer-tui/internal/cache"
)

const (
	baseURL    = "https://api.tcgplayer.com"
	tokenURL   = baseURL + "/token"
	apiVersion = "v1.39.0"
)

type Client struct {
	httpClient *http.Client
	token      string
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	UserName    string `json:"userName"`
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) Authenticate(publicKey, privateKey string) error {
	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	data.Set("client_id", publicKey)
	data.Set("client_secret", privateKey)

	req, err := http.NewRequest("POST", tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("authentication failed (status %d): %s", resp.StatusCode, string(body))
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	c.token = tokenResp.AccessToken

	// Cache the token
	if err := cache.SaveToken(tokenResp.AccessToken, tokenResp.TokenType, tokenResp.ExpiresIn); err != nil {
		return fmt.Errorf("failed to cache token: %w", err)
	}

	return nil
}

func (c *Client) LoadCachedToken() error {
	tokenCache, err := cache.LoadToken()
	if err != nil {
		return err
	}

	c.token = tokenCache.AccessToken
	return nil
}

func (c *Client) EnsureAuthenticated() error {
	// Try to load cached token
	if cache.IsTokenValid() {
		return c.LoadCachedToken()
	}

	// Try to get credentials from environment
	publicKey := os.Getenv("TCGPLAYER_PUBLIC_KEY")
	privateKey := os.Getenv("TCGPLAYER_PRIVATE_KEY")

	if publicKey == "" || privateKey == "" {
		return fmt.Errorf("no valid cached token and credentials not found in environment")
	}

	return c.Authenticate(publicKey, privateKey)
}

type APIResponse struct {
	Success    bool            `json:"success"`
	Errors     []string        `json:"errors"`
	Results    json.RawMessage `json:"results,omitempty"`
	TotalItems *int            `json:"totalItems,omitempty"`
}

func (c *Client) doRequest(method, endpoint string, body interface{}) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(jsonData)
	}

	requestURL := fmt.Sprintf("%s/%s/%s", baseURL, apiVersion, endpoint)
	req, err := http.NewRequest(method, requestURL, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return responseBody, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(responseBody))
	}

	return responseBody, nil
}

func (c *Client) Get(endpoint string) ([]byte, error) {
	return c.doRequest("GET", endpoint, nil)
}

func (c *Client) Post(endpoint string, body interface{}) ([]byte, error) {
	return c.doRequest("POST", endpoint, body)
}
