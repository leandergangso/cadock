package account

import (
	"app/internal/server/api"
	"app/internal/server/session"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"

	"app/pkg/jsonutils"
)

type UserDTO struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

func FindAccount(srv *Service) api.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		sess, err := session.GetContext(r.Context())
		if err != nil {
			slog.Error("get session context", slog.String("error", err.Error()))
			return err
		}
		user, err := srv.repo.FindUser(r.Context(), sess.UserID)
		if err != nil {
			slog.Error("find user", slog.String("error", err.Error()))
			return err
		}
		data := UserDTO{
			ID:    user.ID,
			Email: user.Email,
		}
		return jsonutils.EncodeResponse(w, r, http.StatusOK, data)
	}
}

func GenerateMagicCode(srv *Service) api.Handler {
	type Body struct {
		Email string `json:"email"`
	}
	return func(w http.ResponseWriter, r *http.Request) error {
		body, err := jsonutils.DecodeRequest[Body](r)
		if err != nil {
			return jsonutils.EncodeResponse(w, r, http.StatusBadRequest, api.ErrDefaultResponse{Msg: "Bad request."})
		}
		if body.Email == "" {
			return jsonutils.EncodeResponse(w, r, http.StatusBadRequest, api.ErrDefaultResponse{Msg: "Email can't be empty."})
		}
		magicID, err := srv.CreateAndSendMagicCode(r.Context(), body.Email)
		if err != nil {
			if errors.Is(err, ErrInvalidEmail) {
				return jsonutils.EncodeResponse(w, r, http.StatusBadRequest, api.ErrDefaultResponse{Msg: "Invalid or bad email address."})
			}
			return err
		}
		http.SetCookie(w, &http.Cookie{
			Name:     "magic",
			Value:    magicID,
			Path:     "/web/auth",
			HttpOnly: true,
			Secure:   true,
			MaxAge:   60 * 15,
			SameSite: http.SameSiteLaxMode,
		})
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}

func ValidateMagicCode(srv *Service) api.Handler {
	type Body struct {
		Code string `json:"code"`
	}
	return func(w http.ResponseWriter, r *http.Request) error {
		magicCookie, err := r.Cookie("magic")
		if err != nil {
			return jsonutils.EncodeResponse(w, r, http.StatusBadRequest, api.ErrDefaultResponse{Msg: "Invalid code."})
		}
		body, err := jsonutils.DecodeRequest[Body](r)
		if err != nil {
			return jsonutils.EncodeResponse(w, r, http.StatusBadRequest, api.ErrDefaultResponse{Msg: "Failed to parse data."})
		}
		ipAddr := r.Header.Get("CF-Connecting-IP") // cloudflare header with original user IP
		ip, err := netip.ParseAddr(ipAddr)
		if err != nil {
			ip = netip.IPv4Unspecified()
		}
		magicID := magicCookie.Value
		country := r.Header.Get("CF-IPCountry") // cloudflare header with user country
		sessionToken, err := srv.ValidateMagicCode(r.Context(), ValidateMagicCodeCommand{
			MagicID:     magicID,
			Code:        body.Code,
			CountryCode: country,
			IpAddress:   ip,
			UserAgent:   r.UserAgent(),
		})
		if err != nil {
			if errors.Is(err, ErrInvalidEmail) {
				return jsonutils.EncodeResponse(w, r, http.StatusBadRequest, api.ErrDefaultResponse{Msg: "Invalid or bad email address."})
			}
			if errors.Is(err, ErrInvalidCode) {
				return jsonutils.EncodeResponse(w, r, http.StatusUnauthorized, api.ErrDefaultResponse{Msg: "Invalid code."})
			}
			return err
		}
		http.SetCookie(w, &http.Cookie{
			Name:     "magic",
			Value:    "",
			Path:     "/web/auth",
			HttpOnly: true,
			Secure:   true,
			MaxAge:   -1,
			SameSite: http.SameSiteLaxMode,
		})
		err = session.SetCookie(w, sessionToken)
		if err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}

func Signout(srv *Service) api.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		sessID, _ := session.GetCookieValue(r)
		if sessID != "" {
			session.DeleteCookie(w)
			_ = srv.DeleteSession(r.Context(), sessID)
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}
