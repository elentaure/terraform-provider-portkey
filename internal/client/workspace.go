// Workspace represents a Portkey workspace
package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Workspace struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateWorkspaceRequest represents the request to create a workspace
type CreateWorkspaceRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// UpdateWorkspaceRequest represents the request to update a workspace
type UpdateWorkspaceRequest struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

// CreateWorkspace creates a new workspace
func (c *Client) CreateWorkspace(ctx context.Context, req CreateWorkspaceRequest) (*Workspace, error) {
	respBody, err := c.doRequest(ctx, http.MethodPost, "/admin/workspaces", req)
	if err != nil {
		return nil, err
	}

	var workspace Workspace
	if err := json.Unmarshal(respBody, &workspace); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return &workspace, nil
}

// GetWorkspace retrieves a workspace by ID
func (c *Client) GetWorkspace(ctx context.Context, id string) (*Workspace, error) {
	respBody, err := c.doRequest(ctx, http.MethodGet, "/admin/workspaces/"+id, nil)
	if err != nil {
		return nil, err
	}

	var workspace Workspace
	if err := json.Unmarshal(respBody, &workspace); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return &workspace, nil
}

// ListWorkspaces retrieves all workspaces
func (c *Client) ListWorkspaces(ctx context.Context) ([]Workspace, error) {
	respBody, err := c.doRequest(ctx, http.MethodGet, "/admin/workspaces", nil)
	if err != nil {
		return nil, err
	}

	var response struct {
		Data []Workspace `json:"data"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return response.Data, nil
}

// UpdateWorkspace updates a workspace
func (c *Client) UpdateWorkspace(ctx context.Context, id string, req UpdateWorkspaceRequest) (*Workspace, error) {
	respBody, err := c.doRequest(ctx, http.MethodPut, "/admin/workspaces/"+id, req)
	if err != nil {
		return nil, err
	}

	var workspace Workspace
	if err := json.Unmarshal(respBody, &workspace); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return &workspace, nil
}

// DeleteWorkspace deletes a workspace
func (c *Client) DeleteWorkspace(ctx context.Context, id string) error {
	_, err := c.doRequest(ctx, http.MethodDelete, "/admin/workspaces/"+id, nil)
	return err
}

// WorkspaceMember represents a workspace member
type WorkspaceMember struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	WorkspaceID string    `json:"workspace_id"`
	Role        string    `json:"role"`
	CreatedAt   time.Time `json:"created_at"`
}

// AddWorkspaceMemberRequest represents the request to add a workspace member
type AddWorkspaceMemberRequest struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

// AddWorkspaceMember adds a member to a workspace
func (c *Client) AddWorkspaceMember(ctx context.Context, workspaceID string, req AddWorkspaceMemberRequest) (*WorkspaceMember, error) {
	path := fmt.Sprintf("/admin/workspaces/%s/members", workspaceID)
	respBody, err := c.doRequest(ctx, http.MethodPost, path, req)
	if err != nil {
		return nil, err
	}

	var member WorkspaceMember
	if err := json.Unmarshal(respBody, &member); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return &member, nil
}

// GetWorkspaceMember retrieves a workspace member
func (c *Client) GetWorkspaceMember(ctx context.Context, workspaceID, memberID string) (*WorkspaceMember, error) {
	path := fmt.Sprintf("/admin/workspaces/%s/members/%s", workspaceID, memberID)
	respBody, err := c.doRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var member WorkspaceMember
	if err := json.Unmarshal(respBody, &member); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return &member, nil
}

// ListWorkspaceMembers retrieves all members of a workspace
func (c *Client) ListWorkspaceMembers(ctx context.Context, workspaceID string) ([]WorkspaceMember, error) {
	path := fmt.Sprintf("/admin/workspaces/%s/members", workspaceID)
	respBody, err := c.doRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var response struct {
		Data []WorkspaceMember `json:"data"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return response.Data, nil
}

// UpdateWorkspaceMemberRequest represents the request to update a workspace member
type UpdateWorkspaceMemberRequest struct {
	Role string `json:"role"`
}

// UpdateWorkspaceMember updates a workspace member's role
func (c *Client) UpdateWorkspaceMember(ctx context.Context, workspaceID, memberID string, req UpdateWorkspaceMemberRequest) (*WorkspaceMember, error) {
	path := fmt.Sprintf("/admin/workspaces/%s/members/%s", workspaceID, memberID)
	respBody, err := c.doRequest(ctx, http.MethodPut, path, req)
	if err != nil {
		return nil, err
	}

	var member WorkspaceMember
	if err := json.Unmarshal(respBody, &member); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return &member, nil
}

// RemoveWorkspaceMember removes a member from a workspace
func (c *Client) RemoveWorkspaceMember(ctx context.Context, workspaceID, memberID string) error {
	path := fmt.Sprintf("/admin/workspaces/%s/members/%s", workspaceID, memberID)
	_, err := c.doRequest(ctx, http.MethodDelete, path, nil)
	return err
}
