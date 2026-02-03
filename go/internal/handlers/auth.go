package handlers

import (
	"net/http"
	"rif/internal/consts/errs"
	"rif/internal/consts/keys"
	"rif/internal/consts/params"
	"rif/internal/dto"
	"rif/internal/web"
)

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		username := r.FormValue(params.Username)
		password := r.FormValue(params.Password)

		user, err := h.AuthService.Authenticate(username, password)
		if err != nil {
			data := &dto.FormPageData{
				BasePageData: dto.BasePageData{},
				Error:        errs.InvalidCredentials,
			}
			h.Renderer.Render(w, r, web.PageLogin, data)
			return
		}

		// Create signed session
		sessionToken, err := h.AuthService.CreateSession(user.ID)
		if err != nil {
			http.Error(w, "Failed to create session", http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     keys.SessionCookieName,
			Value:    sessionToken,
			Path:     "/",
			HttpOnly: true, // Security best practice
		})

		http.Redirect(w, r, web.PathHome, http.StatusSeeOther)
		return
	}
	h.Renderer.Render(w, r, web.PageLogin, nil)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:   keys.SessionCookieName,
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
	http.Redirect(w, r, web.PathHome, http.StatusSeeOther)
}
