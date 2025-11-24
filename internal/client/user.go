package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// User represents a Portkey user
type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GetUser retrieves a user by ID
func (c *Client) GetUser(ctx context.Context, id string) (*User, error) {
	respBody, err := c.doRequest(ctx, http.MethodGet, "/admin/users/"+id, nil)
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(respBody, &user); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return &user, nil
}

// ListUsers retrieves all users
func (c *Client) ListUsers(ctx context.Context) ([]User, error) {
	respBody, err := c.doRequest(ctx, http.MethodGet, "/admin/users", nil)
	if err != nil {
		return nil, err
	}

	var response struct {
		Data []User `json:"data"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return response.Data, nil
}

// UpdateUserRequest represents the request to update a user
type UpdateUserRequest struct {
	Role string `json:"role,omitempty"`
}

// UpdateUser updates a user
func (c *Client) UpdateUser(ctx context.Context, id string, req UpdateUserRequest) (*User, error) {
	respBody, err := c.doRequest(ctx, http.MethodPut, "/admin/users/"+id, req)
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(respBody, &user); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return &user, nil
}

// DeleteUser removes a user
func (c *Client) DeleteUser(ctx context.Context, id string) error {
	_, err := c.doRequest(ctx, http.MethodDelete, "/admin/users/"+id, nil)
	return err
}

// UserInvite represents a user invitation
type UserInvite struct {
	ID         string                   `json:"id"`
	Email      string                   `json:"email"`
	Role       string                   `json:"role"`
	Status     string                   `json:"status"`
	Workspaces []WorkspaceInviteDetails `json:"workspaces,omitempty"`
	CreatedAt  time.Time                `json:"created_at"`
	ExpiresAt  time.Time                `json:"expires_at"`
}

// WorkspaceInviteDetails represents workspace details in an invitation
type WorkspaceInviteDetails struct {
	ID   string `json:"id"`
	Role string `json:"role"`
}

// CreateUserInviteRequest represents the request to invite a user
type CreateUserInviteRequest struct {
	Email                  string                   `json:"email"`
	Role                   string                   `json:"role"`
	Workspaces             []WorkspaceInviteDetails `json:"workspaces,omitempty"`
	WorkspaceAPIKeyDetails *APIKeyDetails           `json:"workspace_api_key_details,omitempty"`
}

// APIKeyDetails represents API key configuration for user invites
type APIKeyDetails struct {
	Scopes []string `json:"scopes"`
}

// InviteUser sends an invitation to a user
func (c *Client) InviteUser(ctx context.Context, req CreateUserInviteRequest) (*UserInvite, error) {
	respBody, err := c.doRequest(ctx, http.MethodPost, "/admin/users/invites", req)
	if err != nil {
		return nil, err
	}

	var invite UserInvite
	if err := json.Unmarshal(respBody, &invite); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return &invite, nil
}

// GetUserInvite retrieves a user invitation by ID
func (c *Client) GetUserInvite(ctx context.Context, id string) (*UserInvite, error) {
	respBody, err := c.doRequest(ctx, http.MethodGet, "/admin/users/invites/"+id, nil)
	if err != nil {
		return nil, err
	}

	var invite UserInvite
	if err := json.Unmarshal(respBody, &invite); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return &invite, nil
}

// ListUserInvites retrieves all user invitations
func (c *Client) ListUserInvites(ctx context.Context) ([]UserInvite, error) {
	respBody, err := c.doRequest(ctx, http.MethodGet, "/admin/users/invites", nil)
	if err != nil {
		return nil, err
	}

	var response struct {
		Data []UserInvite `json:"data"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return response.Data, nil
}

// DeleteUserInvite deletes a user invitation
func (c *Client) DeleteUserInvite(ctx context.Context, id string) error {
	_, err := c.doRequest(ctx, http.MethodDelete, "/admin/users/invites/"+id, nil)
	return err
}
