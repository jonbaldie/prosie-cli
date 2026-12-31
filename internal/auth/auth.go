package auth

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jonbaldie/prosie-cli/internal/client"
	"github.com/jonbaldie/prosie-cli/internal/config"
)

// StatusResult contains user authentication status and metadata.
type StatusResult struct {
	Authenticated bool         `json:"authenticated"`
	ApiURL        string       `json:"api_url"`
	TokenSource   string       `json:"token_source"`
	Scopes        []string     `json:"scopes,omitempty"`
	User          *client.User `json:"user,omitempty"`
}

// LoginResult contains output details from a successful login action.
type LoginResult struct {
	Status string       `json:"status"`
	ApiURL string       `json:"api_url"`
	User   *client.User `json:"user,omitempty"`
	Scopes []string     `json:"scopes,omitempty"`
}

// LogoutResult contains the status of a logout action.
type LogoutResult struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// LoginWithToken validates a personal access token against GET /api/user and stores it in config.
func LoginWithToken(ctx context.Context, cfgPath, baseURL, token string, httpClient *http.Client) (*LoginResult, error) {
	if token == "" {
		return nil, fmt.Errorf("token cannot be empty")
	}

	cli := client.New(baseURL, token, httpClient)
	user, err := cli.GetUser(ctx)
	if err != nil {
		return nil, fmt.Errorf("token verification failed: %w", err)
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, fmt.Errorf("token verification failed: %w", err)
	}

	cfg.Token = token
	cfg.ApiURL = baseURL
	// Default scopes for personal access tokens
	if len(cfg.Scopes) == 0 {
		cfg.Scopes = []string{"read", "write", "generate"}
	}

	if err := config.Save(cfgPath, cfg); err != nil {
		return nil, fmt.Errorf("failed to save configuration: %w", err)
	}

	return &LoginResult{
		Status: "authenticated",
		ApiURL: baseURL,
		User:   user,
		Scopes: cfg.Scopes,
	}, nil
}

// InspectStatus resolves the active credentials and queries the server for user details.
func InspectStatus(ctx context.Context, cfgPath string, httpClient *http.Client) (*StatusResult, error) {
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, err
	}

	apiURL := config.ResolveApiURL(cfg)
	token, source := config.ResolveToken(cfg)

	if token == "" {
		return &StatusResult{
			Authenticated: false,
			ApiURL:        apiURL,
			TokenSource:   source,
		}, nil
	}

	cli := client.New(apiURL, token, httpClient)
	user, err := cli.GetUser(ctx)
	if err != nil {
		return &StatusResult{
			Authenticated: false,
			ApiURL:        apiURL,
			TokenSource:   source,
		}, fmt.Errorf("failed to verify token with %s: %w", apiURL, err)
	}

	scopes := cfg.Scopes
	if len(scopes) == 0 {
		scopes = []string{"read", "write", "generate"}
	}

	return &StatusResult{
		Authenticated: true,
		ApiURL:        apiURL,
		TokenSource:   source,
		Scopes:        scopes,
		User:          user,
	}, nil
}

// Logout uses only the saved origin and token, even when the environment overrides them.
func Logout(ctx context.Context, cfgPath string, httpClient *http.Client) (*LogoutResult, error) {
	cfg, loadErr := config.Load(cfgPath)
	hasToken := loadErr == nil && cfg.Token != ""
	revoked := false
	if hasToken {
		revokeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		revoked = client.RevokeCurrentToken(revokeCtx, client.New(cfg.ApiURL, cfg.Token, httpClient))
	}

	if err := config.Clear(cfgPath); err != nil {
		if revoked {
			return nil, fmt.Errorf("token revoked but failed to clear stored credentials: %w", err)
		}
		return nil, fmt.Errorf("failed to clear stored credentials: %w", err)
	}

	if loadErr != nil || (hasToken && !revoked) {
		return &LogoutResult{Status: "local_only", Message: "Cleared local credentials. Could not revoke the saved token. Check your API tokens in Prosie."}, nil
	}
	return &LogoutResult{
		Status:  "logged_out",
		Message: "Logged out successfully",
	}, nil
}
