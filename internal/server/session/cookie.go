package session

import (
	"net/http"
)

type sessionCookie string

const (
	cookieSessionToken sessionCookie = "session_token"
)

func SetCookie(w http.ResponseWriter, token string) error {
	cookie := createSessionCookie(token)
	http.SetCookie(w, cookie)
	return nil
}

func GetCookieValue(r *http.Request) (string, error) {
	cookie, err := r.Cookie(string(cookieSessionToken))
	if err != nil {
		return "", err
	}
	return cookie.Value, nil
}

func DeleteCookie(w http.ResponseWriter) {
	cookie := createSessionCookie("")
	cookie.MaxAge = -1
	http.SetCookie(w, cookie)
}

func createSessionCookie(value string) *http.Cookie {
	return &http.Cookie{
		Name:     string(cookieSessionToken),
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		MaxAge:   60 * 60 * 60 * 8,
		SameSite: http.SameSiteLaxMode,
	}
}
