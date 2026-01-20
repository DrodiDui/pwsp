package workspace

import (
	"pwsp/internal/api/member"
	"pwsp/internal/api/reference"
)

type Workspace struct {
	WorkspaceID      int64               `json:"workspaceId"`
	WorkspaceName    string              `json:"workspaceName"`
	Description      string              `json:"description"`
	WorkspaceStatus  reference.Reference `json:"workspaceStatus"`
	WorkspaceVisible reference.Reference `json:"workspaceVisible"`
	CreatedDate      string              `json:"createdDate"`
	Owner            member.Member       `json:"owner"`
}
