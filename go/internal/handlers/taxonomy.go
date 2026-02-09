package handlers

import (
	"fmt"
	"net/http"
	"rif/internal/consts/errs"
	"rif/internal/consts/params"
	"rif/internal/dto"
	"rif/internal/web"
	"rif/internal/web/pagination"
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

	data := &dto.ListPageData{
		BasePageData: dto.BasePageData{
			Title:    classifier.Name,
			Headline: classifier.Name,
		},
		Nodes:      nodes,
		Page:       page,
		TotalPages: pagination.CalculateTotalPages(total, limit),
		Paginator:  pagination.Make(page, pagination.CalculateTotalPages(total, limit)),
		BaseURL:    fmt.Sprintf(web.PathClassifierView, id),
	}

	h.Renderer.Render(w, r, data)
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

	data := &dto.ListPageData{
		BasePageData: dto.BasePageData{
			Title:       term.Name,
			Headline:    term.Name,
			CurrentTerm: term,
		},
		Nodes:      nodes,
		Page:       page,
		TotalPages: pagination.CalculateTotalPages(total, limit),
		Paginator:  pagination.Make(page, pagination.CalculateTotalPages(total, limit)),
		BaseURL:    fmt.Sprintf(web.PathTermView, id),
	}

	h.Renderer.Render(w, r, data)
}
