package handlers

import (
	"net/http"
	"rif/internal/renderer"
	"rif/internal/utils"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) ClassifierView(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	terms, _ := h.TaxonomyService.GetTerms(id)
	var termIDs []int64
	for _, t := range terms {
		termIDs = append(termIDs, t.ID)
	}

	pageStr := r.URL.Query().Get("page")
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	limit := 10

	nodes, total, err := h.NodeService.GetNodesPaginated(termIDs, page, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	classifier, _ := h.TaxonomyService.GetClassifier(id)

	userID := r.Context().Value("user_id")
	var uid int64
	if idStr, ok := userID.(string); ok {
		uid, _ = strconv.ParseInt(idStr, 10, 64)
	}

	data := h.ViewService.GetCommonData(uid)
	data.Title = classifier.Name
	data.Headline = classifier.Name
	data.Nodes = nodes
	data.Page = page
	data.TotalPages = int((total + int64(limit) - 1) / int64(limit))
	data.Paginator = utils.MakePaginator(page, data.TotalPages)

	renderer.Render(w, "node/list.html", data)
}

func (h *Handler) TermView(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	term, err := h.TaxonomyService.GetTerm(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	pageStr := r.URL.Query().Get("page")
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	limit := 10

	nodes, total, err := h.NodeService.GetNodesPaginated([]int64{id}, page, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	userID := r.Context().Value("user_id")
	var uid int64
	if idStr, ok := userID.(string); ok {
		uid, _ = strconv.ParseInt(idStr, 10, 64)
	}

	data := h.ViewService.GetCommonData(uid)
	data.Title = term.Name
	data.Headline = term.Name
	data.CurrentTerm = term // Pass term object
	data.Nodes = nodes
	data.Page = page
	data.TotalPages = int((total + int64(limit) - 1) / int64(limit))
	data.Paginator = utils.MakePaginator(page, data.TotalPages)

	renderer.Render(w, "node/list.html", data)
}
