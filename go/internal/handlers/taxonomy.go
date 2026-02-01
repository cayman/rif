package handlers

import (
	"net/http"
	"rif/internal/consts/errs"
	"rif/internal/consts/keys"
	"rif/internal/consts/params"
	"rif/internal/web"
	"rif/internal/web/pagination"
	"rif/internal/web/renderer"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) ClassifierView(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, params.ID)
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

	pageStr := r.URL.Query().Get(params.Page)
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	limit := params.DefaultPageLimit

	nodes, total, err := h.NodeService.GetNodesPaginated(termIDs, page, limit)
	if err != nil {
		http.Error(w, errs.InternalServer, http.StatusInternalServerError)
		return
	}

	classifier, _ := h.TaxonomyService.GetClassifier(id)

	userID := r.Context().Value(keys.UserID)
	var uid int64
	if idStr, ok := userID.(string); ok {
		uid, _ = strconv.ParseInt(idStr, 10, 64)
	}

	data := h.ViewService.GetCommonData(uid)
	data.Title = classifier.Name
	data.Headline = classifier.Name
	data.Nodes = nodes
	data.Page = page
	data.TotalPages = pagination.CalculateTotalPages(total, limit)
	data.Paginator = pagination.Make(page, data.TotalPages)

	renderer.Render(w, web.PageNodeList, data)
}

func (h *Handler) TermView(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, params.ID)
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

	pageStr := r.URL.Query().Get(params.Page)
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	limit := params.DefaultPageLimit

	nodes, total, err := h.NodeService.GetNodesPaginated([]int64{id}, page, limit)
	if err != nil {
		http.Error(w, errs.InternalServer, http.StatusInternalServerError)
		return
	}

	userID := r.Context().Value(keys.UserID)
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
	data.TotalPages = pagination.CalculateTotalPages(total, limit)
	data.Paginator = pagination.Make(page, data.TotalPages)

	renderer.Render(w, web.PageNodeList, data)
}
