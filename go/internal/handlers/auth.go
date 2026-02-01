package handlers

import (
	"net/http"
	"rif/internal/consts/errs"
	"rif/internal/consts/keys"
	"rif/internal/consts/params"
	"rif/internal/dto"
	"rif/internal/web"
	"rif/internal/web/renderer"
	"rif/internal/web/urls"
	"strconv"
)

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		username := r.FormValue(params.Username)
		password := r.FormValue(params.Password)

		user, err := h.AuthService.Authenticate(username, password)
		if err != nil {
			data := dto.PageData{Error: errs.InvalidCredentials}
			renderer.Render(w, web.PageLogin, data)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:  keys.SessionCookieName,
			Value: strconv.FormatInt(user.ID, 10),
			Path:  "/",
		})

		http.Redirect(w, r, urls.Home(), http.StatusSeeOther)
		return
	}
	renderer.Render(w, web.PageLogin, nil)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:   keys.SessionCookieName,
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
	http.Redirect(w, r, urls.Home(), http.StatusSeeOther)
}
