package handlers

import (
	"fmt"
	"net/http"
	"rif/internal/consts/params"
	"rif/internal/web"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) AddComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := chi.URLParam(r, params.ID)
	nodeID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	err = r.ParseForm()
	if err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	// 1. Honeypot check
	if r.FormValue("email") != "" {
		// It's a bot! Silently redirect.
		http.Redirect(w, r, fmt.Sprintf(web.PathNodeDetail, nodeID), http.StatusSeeOther)
		return
	}

	// 2. Time-based check
	token := r.FormValue("form_id")
	duration, err := h.AuthService.ValidateFormId(token)
	if err != nil {
		http.Error(w, "Invalid token", http.StatusBadRequest)
		return
	}

	// If form submitted too fast (e.g., < 3 seconds)
	if duration < 3*time.Second {
		http.Error(w, "You are typing too fast!", http.StatusBadRequest)
		return
	}

	// If token is too old (e.g., > 1 hour)
	if duration > 1*time.Hour {
		http.Error(w, "Form expired, please refresh", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	text := r.FormValue("text")

	if name == "" || text == "" {
		http.Error(w, "Name and text are required", http.StatusBadRequest)
		return
	}

	// Get IP
	ip := r.RemoteAddr

	err = h.CommentService.AddComment(nodeID, name, text, ip)
	if err != nil {
		http.Error(w, "Failed to add comment", http.StatusInternalServerError)
		return
	}

	// Redirect back to the node page
	http.Redirect(w, r, fmt.Sprintf(web.PathNodeDetail, nodeID), http.StatusSeeOther)
}
