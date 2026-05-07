package workspace

import (
	"context"
	"time"
)

type OpenAPIWorkspaceDTO struct {
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

func GetWorkspace(srv *Service) func(ctx context.Context, data *struct{}) (*OpenAPIWorkspaceDTO, error) {
	return func(ctx context.Context, data *struct{}) (*OpenAPIWorkspaceDTO, error) {
		token, err := srv.repo.FindToken(ctx, "")
		if err != nil {
			return nil, err
		}
		ws, err := srv.repo.FindWorkspace(ctx, token.WorkspaceID)
		if err != nil {
			return nil, err
		}
		return &OpenAPIWorkspaceDTO{
			Name:      ws.Name,
			Role:      ws.Role,
			CreatedAt: ws.CreatedAt,
		}, nil
	}
}
