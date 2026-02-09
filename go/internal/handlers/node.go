package handlers

import (
	"fmt"
	"net/http"
	"rif/internal/consts/errs"
	"rif/internal/consts/params"
	"rif/internal/dto"
	"rif/internal/models"
	"rif/internal/web"
	"rif/internal/web/pagination"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	pageStr := r.URL.Query().Get(params.Page)
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	limit := params.DefaultPageLimit

	nodes, total, err := h.NodeService.GetNodesPaginated(models.MainPageTerms, page, limit)
	if err != nil {
		http.Error(w, errs.InternalServer, http.StatusInternalServerError)
		return
	}

	data := &dto.ListPageData{
		BasePageData: dto.BasePageData{
			Title:    TitleMain,
			Headline: HeadlineNew,
		},
		Nodes:      nodes,
		Page:       page,
		TotalPages: pagination.CalculateTotalPages(total, limit),
		Paginator:  pagination.Make(page, pagination.CalculateTotalPages(total, limit)),
		BaseURL:    web.PathHome,
	}

	h.Renderer.Render(w, r, data)
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get(params.Query)
	pageStr := r.URL.Query().Get(params.Page)
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	limit := params.DefaultPageLimit

	nodes, total, err := h.NodeService.SearchNodes(query, page, limit)
	if err != nil {
		http.Error(w, errs.InternalServer, http.StatusInternalServerError)
		return
	}

	data := &dto.ListPageData{
		BasePageData: dto.BasePageData{
			Title:    TitleSearch + query,
			Headline: HeadlineSearch + query,
		},
		Nodes:      nodes,
		Page:       page,
		TotalPages: pagination.CalculateTotalPages(total, limit),
		Paginator:  pagination.Make(page, pagination.CalculateTotalPages(total, limit)),
		BaseURL:    fmt.Sprintf("%s?%s=%s", web.PathSearch, params.Query, query),
	}

	h.Renderer.Render(w, r, data)
}

func (h *Handler) NodeDetail(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, params.ID)
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	n, err := h.NodeService.GetNode(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	var termID int64 = 1
	if len(n.Terms) > 0 {
		termID = n.Terms[0].ID
	}

	next, _ := h.NodeService.GetNextNode(n.Date, termID)
	prev, _ := h.NodeService.GetPrevNode(n.Date, termID)

	// Logic to enable/disable comments
	withComments := true

	var comments []models.Comment
	var formId string

	if withComments {
		comments, _ = h.CommentService.GetComments(n.ID)
		formId, _ = h.AuthService.GenerateFormId()
	}

	data := &dto.NodeWithCommentsPage{
		NodePageData: dto.NodePageData{
			BasePageData: dto.BasePageData{
				Title: n.Title,
			},
			Node: n,
			Next: next,
			Prev: prev,
		},
		Comments: comments,
		FormId:   formId,
	}

	h.Renderer.Render(w, r, data)
}

func (h *Handler) NodeCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}

		n := &models.Node{
			Title:  r.FormValue(params.Title),
			Text:   r.FormValue(params.Text),
			TypeID: models.NodeTypeVerse,
		}

		if err := h.NodeService.CreateNode(n); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, fmt.Sprintf(web.PathNodeDetail, n.ID), http.StatusSeeOther)
		return
	}

	data := &dto.FormPageData{
		BasePageData: dto.BasePageData{
			Title: TitleAddNode,
		},
		Action: web.PathNodeAdd,
	}

	h.Renderer.Render(w, r, data)
}

func (h *Handler) NodeEdit(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, params.ID)
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	n, err := h.NodeService.GetNode(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if r.Method == http.MethodPost {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}

		n.Title = r.FormValue(params.Title)
		n.Text = r.FormValue(params.Text)

		if err := h.NodeService.UpdateNode(n); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, fmt.Sprintf(web.PathNodeDetail, n.ID), http.StatusSeeOther)
		return
	}

	data := &dto.FormPageData{
		BasePageData: dto.BasePageData{
			Title: TitleEditNode,
		},
		Node:   n,
		Action: fmt.Sprintf(web.PathNodeEdit, id),
	}

	h.Renderer.Render(w, r, data)
}

func (h *Handler) NodeDelete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, params.ID)
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if err := h.NodeService.DeleteNode(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, web.PathHome, http.StatusSeeOther)
}
