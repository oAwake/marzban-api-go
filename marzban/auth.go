package marzban

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Token struct {
	AccessToken string         `json:"access_token"`
	TokenType   string         `json:"token_type"`
	ExpiresIn   *time.Duration `json:"-"`
}

func (c *Client) GetToken() (*Token, error) {
	requestURL := fmt.Sprintf("%s/api/admin/token", c.cfg.URL)

	form := url.Values{}
	form.Set("username", c.cfg.Username)
	form.Set("password", c.cfg.Password)

	if c.cfg.LogInputOutPut {
		log.Printf("\nSend Method: POST EndPoint: /api/admin/token Body: %s\n\n", form.Encode())
	}

	req, err := http.NewRequest(http.MethodPost, requestURL, bytes.NewBufferString(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if c.cfg.LogInputOutPut {
		log.Printf("\nResult Method: POST EndPoint: /api/admin/token Body: %s\n\n", string(body))
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var token Token
	if err := json.Unmarshal(body, &token); err != nil {
		return nil, err
	}
	if exp, err := parseJWTExpiration(token.AccessToken); err == nil {
		token.ExpiresIn = exp
		log.Printf("New token obtained, valid until: %s\n", time.Now().Add(*exp).Format(time.RFC3339))
	} else {
		log.Printf("warning: failed to parse JWT expiration: %v", err)
	}

	return &token, nil
}

func (c *Client) checkToken() error {
	if c.token == nil || c.token.AccessToken == "" {
		token, err := c.GetToken()
		if err != nil {
			return fmt.Errorf("failed to get new token: %w", err)
		}
		c.token = token
		return nil
	}

	if c.token.ExpiresIn != nil && *c.token.ExpiresIn <= 0 {
		token, err := c.GetToken()
		if err != nil {
			return fmt.Errorf("failed to refresh token: %w", err)
		}
		c.token = token
		return nil
	}

	return nil
}

func parseJWTExpiration(token string) (*time.Duration, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid JWT token format")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("failed to decode JWT payload: %w", err)
	}

	var claims struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JWT payload: %w", err)
	}

	expiration := time.Until(time.Unix(claims.Exp, 0))
	return &expiration, nil
}
