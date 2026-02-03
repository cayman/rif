package handlers

import (
	"fmt"
	"net/http"
	"rif/internal/consts/errs"
	"rif/internal/consts/keys"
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

	userID := r.Context().Value(keys.UserID)

	base := h.NewBasePage(userID, TitleMain)
	base.Headline = HeadlineNew

	data := &dto.ListPage{
		BasePage:   base,
		Nodes:      nodes,
		Page:       page,
		TotalPages: pagination.CalculateTotalPages(total, limit),
		Paginator:  pagination.Make(page, pagination.CalculateTotalPages(total, limit)),
	}

	h.Renderer.Render(w, r, web.PageNodeList, data)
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

	userID := r.Context().Value(keys.UserID)

	base := h.NewBasePage(userID, TitleSearch+query)
	base.Headline = HeadlineSearch + query

	data := &dto.ListPage{
		BasePage:   base,
		Nodes:      nodes,
		Page:       page,
		TotalPages: pagination.CalculateTotalPages(total, limit),
		Paginator:  pagination.Make(page, pagination.CalculateTotalPages(total, limit)),
	}

	h.Renderer.Render(w, r, web.PageNodeList, data)
}

func (h *Handler) NodeDetail(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, params.ID)
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	node, err := h.NodeService.GetNode(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	var termID int64 = 1
	if len(node.Terms) > 0 {
		termID = node.Terms[0].ID
	}

	next, _ := h.NodeService.GetNextNode(node.Date, termID)
	prev, _ := h.NodeService.GetPrevNode(node.Date, termID)

	userID := r.Context().Value(keys.UserID)

	base := h.NewBasePage(userID, node.Title)

	data := &dto.NodePage{
		BasePage: base,
		Node:     node,
		Next:     next,
		Prev:     prev,
	}

	h.Renderer.Render(w, r, web.PageNodeDetail, data)
}

func (h *Handler) NodeCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}

		node := &models.Node{
			Title:  r.FormValue(params.Title),
			Text:   r.FormValue(params.Text),
			TypeID: models.NodeTypeVerse,
		}

		if err := h.NodeService.CreateNode(node); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, fmt.Sprintf(web.PathNodeDetail, node.ID), http.StatusSeeOther)
		return
	}

	userID := r.Context().Value(keys.UserID)

	base := h.NewBasePage(userID, TitleAddNode)

	data := &dto.FormPage{
		BasePage: base,
		Action:   web.PathNodeAdd,
	}

	h.Renderer.Render(w, r, web.PageNodeForm, data)
}

func (h *Handler) NodeEdit(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, params.ID)
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	node, err := h.NodeService.GetNode(id)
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

		node.Title = r.FormValue(params.Title)
		node.Text = r.FormValue(params.Text)

		if err := h.NodeService.UpdateNode(node); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, fmt.Sprintf(web.PathNodeDetail, node.ID), http.StatusSeeOther)
		return
	}

	userID := r.Context().Value(keys.UserID)

	base := h.NewBasePage(userID, TitleEditNode)

	data := &dto.FormPage{
		BasePage: base,
		Node:     node,
		Action:   fmt.Sprintf(web.PathNodeEdit, id),
	}

	h.Renderer.Render(w, r, web.PageNodeForm, data)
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
