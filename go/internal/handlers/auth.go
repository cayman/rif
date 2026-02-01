package handlers

import (
	"net/http"
	"rif/internal/dto"
	"rif/internal/renderer"
	"strconv"
)

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		username := r.FormValue("username")
		password := r.FormValue("password")

		user, err := h.AuthService.Authenticate(username, password)
		if err != nil {
			data := dto.PageData{Error: "Invalid credentials"}
			renderer.Render(w, "auth/login.html", data)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:  "user_session",
			Value: strconv.FormatInt(user.ID, 10),
			Path:  "/",
		})

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	renderer.Render(w, "auth/login.html", nil)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:   "user_session",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
