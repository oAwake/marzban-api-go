package marzban

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

type Config struct {
	URL      string
	Username string
	Password string

	// Proxy specifies an optional HTTP proxy (e.g., "http://127.0.0.1:8080").
	// Leave empty if no proxy is needed.
	Proxy string

	// LogInputOutPut enables verbose logging of API requests and responses.
	LogInputOutPut bool

	// TimeZone specifies the local time zone used for time-related operations.
	// If not provided, it defaults to "Asia/Tehran".
	TimeZone *time.Location

	// TimeOut defines the HTTP request timeout in seconds.
	// If set to 0, it defaults to 15 seconds.
	TimeOut int
}

type Client struct {
	cfg    Config
	client *http.Client
	token  *Token
}

type apiErrorDetail struct {
	Detail any `json:"detail"`
}

var (
	ErrBadRequest   = errors.New("bad request")
	ErrUnauthorized = errors.New("unauthorized access")
	ErrNotFound     = errors.New("resource not found")
	ErrConflict     = errors.New("conflict: Resource already exists")
	ErrValidation   = errors.New("validation error")
)

func NewClient(cfg *Config) (*Client, error) {
	if cfg == nil {
		return nil, errors.New("config cannot be nil")
	}
	if cfg.URL == "" || cfg.Username == "" || cfg.Password == "" {
		return nil, errors.New("URL, Username, and Password are required")
	}

	// Set default timezone if not specified
	if cfg.TimeZone == nil {
		var err error
		cfg.TimeZone, err = time.LoadLocation("Asia/Tehran")
		if err != nil {
			return nil, err
		}
	}

	// Configure HTTP transport
	transport := &http.Transport{
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   20,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	// Apply proxy if provided
	if cfg.Proxy != "" {
		proxyURL, err := url.Parse(cfg.Proxy)
		if err != nil {
			return nil, errors.New("invalid proxy URL")
		}
		transport.Proxy = http.ProxyURL(proxyURL)
	}

	// Set HTTP client with timeout
	timeout := 15 * time.Second
	if cfg.TimeOut > 0 {
		timeout = time.Duration(cfg.TimeOut) * time.Second
	}

	client := &Client{
		cfg: *cfg,
		client: &http.Client{
			Transport: transport,
			Timeout:   timeout,
		},
	}
	token, err := client.GetToken()
	if err != nil {
		return nil, err
	}
	client.token = token

	return client, nil
}

func (c *Client) requestBytes(endpoint, method string, data any) ([]byte, error) {
	if err := c.checkToken(); err != nil {
		return nil, err
	}
	requestURL := c.cfg.URL + "/api/" + endpoint

	var body io.Reader
	if data == nil {
		data = map[string]any{}
	}

	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	body = bytes.NewBuffer(jsonBytes)
	if c.cfg.LogInputOutPut {
		log.Printf("\nSend Method: %s URL: %s Body : %+v \n\n", method, requestURL, body)
	}

	req, err := http.NewRequest(method, requestURL, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", c.token.TokenType+" "+c.token.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if c.cfg.LogInputOutPut {
		log.Printf("\nResult Method: %s URL: %s Body : %s \n\n", method, requestURL, string(bodyBytes))
	}

	if err := checkApiError(resp, bodyBytes); err != nil {
		return nil, err
	}

	return bodyBytes, nil
}

func checkApiError(resp *http.Response, bodyBytes []byte) error {
	var err error

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	var d apiErrorDetail
	if len(bodyBytes) > 0 {
		_ = json.Unmarshal(bodyBytes, &d)
	}
	if resp.StatusCode == 400 {
		err = fmt.Errorf("%w: %s", ErrBadRequest, d.Detail)
	} else if resp.StatusCode == 403 {
		err = ErrUnauthorized
	} else if resp.StatusCode == 404 {
		err = fmt.Errorf("%w: %s", ErrNotFound, d.Detail)
	} else if resp.StatusCode == 409 {
		err = fmt.Errorf("%w: %s", ErrConflict, d.Detail)
	} else if resp.StatusCode == 422 {
		err = fmt.Errorf("%w: %s", ErrValidation, d.Detail)
	} else {
		err = fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	return err
}
