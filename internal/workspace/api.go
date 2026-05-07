package workspace

import (
	"app/internal/repo/queries"
	"app/internal/server/api"
	"app/internal/server/session"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"app/pkg/jsonutils"
	"app/pkg/security"
	"app/pkg/uid"
)

type WorkspaceDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

type InviteDTO struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
}

type MemberDTO struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type TokenDTO struct {
	ID          string     `json:"id"`
	WorkspaceID string     `json:"workspace_id"`
	Name        string     `json:"name"`
	Note        string     `json:"note"`
	Scopes      []string   `json:"scopes"`
	Expires_at  *time.Time `json:"expires_at"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

func ListWorkspaces(srv *Service) api.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		sess, err := session.GetContext(r.Context())
		if err != nil {
			return err
		}
		workspaces, err := srv.repo.ListWorkspaces(r.Context(), sess.UserID)
		if err != nil {
			return err
		}
		var data []WorkspaceDTO
		for _, workspace := range workspaces {
			data = append(data, WorkspaceDTO{
				ID:        workspace.ID,
				Name:      workspace.Name,
				Role:      workspace.Role,
				CreatedAt: workspace.CreatedAt.Format(time.DateOnly),
			})
		}
		return jsonutils.EncodeResponse(w, r, http.StatusOK, data)
	}
}

func FindWorkspace(srv *Service) api.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		workspaceID := r.PathValue("workspaceID")
		workspace, err := srv.repo.FindWorkspace(r.Context(), workspaceID)
		if err != nil {
			return err
		}
		data := WorkspaceDTO{
			ID:        workspace.ID,
			Name:      workspace.Name,
			Role:      workspace.Role,
			CreatedAt: workspace.CreatedAt.Format(time.DateOnly),
		}
		return jsonutils.EncodeResponse(w, r, http.StatusOK, data)
	}
}

func UpdateWorkspace(srv *Service) api.Handler {
	type Body struct {
		Name string `json:"name"`
	}
	return func(w http.ResponseWriter, r *http.Request) error {
		workspaceID := r.PathValue("workspaceID")
		body, err := jsonutils.DecodeRequest[Body](r)
		if err != nil {
			return jsonutils.EncodeResponse(w, r, http.StatusBadRequest, api.ErrDefaultResponse{Msg: "Failed to parse data."})
		}
		err = srv.repo.UpdateWorkspaceName(r.Context(), queries.UpdateWorkspaceNameParams{
			ID:   workspaceID,
			Name: body.Name,
		})
		if err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}

func DeleteWorkspace(srv *Service) api.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		//token := session.GetAccessTokenCtx(r.Context())
		//userID := "" // FIX: get session user id and member role - check if user has member role admin/owner
		workspaceID := r.PathValue("workspaceID")
		err := srv.repo.DeleteWorkspace(r.Context(), workspaceID)
		if err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}

func ListWorkspaceInvites(srv *Service) api.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		workspaceID := r.PathValue("workspaceID")
		invites, err := srv.repo.ListInvites(r.Context(), workspaceID)
		if err != nil {
			return err
		}
		var data []InviteDTO
		for _, invite := range invites {
			data = append(data, InviteDTO{
				ID:        invite.ID,
				Email:     invite.Email,
				Role:      invite.Role,
				CreatedAt: invite.CreatedAt,
			})
		}
		return jsonutils.EncodeResponse(w, r, http.StatusOK, data)
	}
}

func AddWorkspaceInvite(srv *Service) api.Handler {
	type Body struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	return func(w http.ResponseWriter, r *http.Request) error {
		// TODO: check if user has admin role
		// sess, err := session.GetContext(r.Context())
		// if err != nil {
		// 	return err
		// }
		workspaceID := r.PathValue("workspaceID")
		body, err := jsonutils.DecodeRequest[Body](r)
		if err != nil {
			return jsonutils.EncodeResponse(w, r, http.StatusBadRequest, api.ErrDefaultResponse{Msg: "Failed to parse data."})
		}
		now := time.Now()
		err = srv.repo.AddInvite(r.Context(), queries.AddInviteParams{
			ID:          uid.NewPrefix("invite"),
			WorkspaceID: workspaceID,
			Email:       body.Email,
			Role:        body.Role,
			ExpiresAt:   now,
			CreatedAt:   now,
		})
		if err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}

func DeleteWorkspaceInvite(srv *Service) api.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		// TODO: check if user has admin role
		// workspaceID := r.PathValue("workspaceID")
		inviteID := r.PathValue("inviteID")
		err := srv.repo.DeleteInvite(r.Context(), inviteID)
		if err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}

func ListWorkspaceMembers(srv *Service) api.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		workspaceID := r.PathValue("workspaceID")
		members, err := srv.repo.ListMembers(r.Context(), workspaceID)
		if err != nil {
			return err
		}
		var data []MemberDTO
		for _, member := range members {
			data = append(data, MemberDTO{
				ID:        member.ID,
				Email:     member.Email,
				Role:      member.Role,
				CreatedAt: member.CreatedAt,
			})
		}
		return jsonutils.EncodeResponse(w, r, http.StatusOK, data)
	}
}

func UpdateWorkspaceMember(srv *Service) api.Handler {
	type Body struct {
		UserID string `json:"user_id"`
		Role   string `json:"role"`
	}
	return func(w http.ResponseWriter, r *http.Request) error {
		// FIX: check if user member has role enough
		body, err := jsonutils.DecodeRequest[Body](r)
		if err != nil {
			return jsonutils.EncodeResponse(w, r, http.StatusBadRequest, api.ErrDefaultResponse{Msg: "Failed to parse data."})
		}
		workspaceID := r.PathValue("workspaceID")
		err = srv.repo.UpdateMemberRole(r.Context(), queries.UpdateMemberRoleParams{
			WorkspaceID: workspaceID,
			UserID:      body.UserID,
			Role:        body.Role,
		})
		if err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}

func DeleteWorkspaceMember(srv *Service) api.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		// FIX: check if user member has role enough
		workspaceID := r.PathValue("workspaceID")
		memberID := r.PathValue("memberID")
		err := srv.repo.DeleteMember(r.Context(), queries.DeleteMemberParams{
			WorkspaceID: workspaceID,
			UserID:      memberID,
		})
		if err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}

func ListWorkspaceTokens(srv *Service) api.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		workspaceID := r.PathValue("workspaceID")
		tokens, err := srv.repo.ListTokens(r.Context(), workspaceID)
		if err != nil {
			return err
		}
		var data []TokenDTO
		for _, token := range tokens {
			data = append(data, TokenDTO{
				ID:          token.ID,
				WorkspaceID: token.WorkspaceID,
				Name:        token.Name,
				Note:        token.Note,
				Scopes:      token.Scopes,
				Expires_at:  token.ExpiresAt,
				LastUsedAt:  token.LastUsedAt,
				CreatedAt:   token.CreatedAt,
			})
		}
		return jsonutils.EncodeResponse(w, r, http.StatusOK, data)
	}
}

func AddWorkspaceTokens(srv *Service) api.Handler {
	type Body struct {
		Name      string     `json:"name"`
		Note      string     `json:"note"`
		Scopes    []string   `json:"scopes"`
		ExpiresAt *time.Time `json:"expires_at"`
	}
	return func(w http.ResponseWriter, r *http.Request) error {
		body, err := jsonutils.DecodeRequest[Body](r)
		if err != nil {
			return jsonutils.EncodeResponse(w, r, http.StatusBadRequest, api.ErrDefaultResponse{Msg: "Failed to parse data."})
		}
		workspaceID := r.PathValue("workspaceID")
		b := make([]byte, 32)
		_, err = rand.Read(b)
		if err != nil {
			return err
		}
		token := hex.EncodeToString(b)
		err = srv.repo.AddToken(r.Context(), queries.AddTokenParams{
			ID:          security.Hash(token),
			WorkspaceID: workspaceID,
			Name:        body.Name,
			Note:        body.Note,
			Scopes:      body.Scopes,
			ExpiresAt:   body.ExpiresAt,
			LastUsedAt:  nil,
			CreatedAt:   time.Now(),
		})
		if err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}

func DeleteWorkspaceTokens(srv *Service) api.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		// FIX: check user role for access
		tokenID := r.PathValue("tokenID")
		err := srv.repo.DeleteToken(r.Context(), tokenID)
		if err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}
