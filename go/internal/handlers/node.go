package handlers

import (
	"net/http"
	"rif/internal/consts/errs"
	"rif/internal/consts/keys"
	"rif/internal/consts/params"
	"rif/internal/models"
	"rif/internal/web"
	"rif/internal/web/pagination"
	"rif/internal/web/renderer"
	"rif/internal/web/urls"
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
	var uid int64
	if idStr, ok := userID.(string); ok {
		uid, _ = strconv.ParseInt(idStr, 10, 64)
	}

	data := h.ViewService.GetCommonData(uid)
	data.Title = TitleMain
	data.Headline = HeadlineNew
	data.Nodes = nodes
	data.Page = page
	data.TotalPages = pagination.CalculateTotalPages(total, limit)
	data.Paginator = pagination.Make(page, data.TotalPages)

	renderer.Render(w, web.PageNodeList, data)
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
	var uid int64
	if idStr, ok := userID.(string); ok {
		uid, _ = strconv.ParseInt(idStr, 10, 64)
	}

	data := h.ViewService.GetCommonData(uid)
	data.Title = TitleSearch + query
	data.Headline = HeadlineSearch + query
	data.Nodes = nodes
	data.Page = page
	data.TotalPages = pagination.CalculateTotalPages(total, limit)
	data.Paginator = pagination.Make(page, data.TotalPages)

	renderer.Render(w, web.PageNodeList, data)
}

func (h *Handler) NodeView(w http.ResponseWriter, r *http.Request) {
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
	var uid int64
	if idStr, ok := userID.(string); ok {
		uid, _ = strconv.ParseInt(idStr, 10, 64)
	}

	data := h.ViewService.GetCommonData(uid)
	data.Title = node.Title
	data.Node = node
	data.Next = next
	data.Prev = prev

	renderer.Render(w, web.PageNodeDetail, data)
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

		http.Redirect(w, r, urls.NodeView(node.ID), http.StatusSeeOther)
		return
	}

	userID := r.Context().Value(keys.UserID)
	var uid int64
	if idStr, ok := userID.(string); ok {
		uid, _ = strconv.ParseInt(idStr, 10, 64)
	}

	data := h.ViewService.GetCommonData(uid)
	data.Title = TitleAddNode
	data.Action = urls.NodeAdd()

	renderer.Render(w, web.PageNodeForm, data)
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

		http.Redirect(w, r, urls.NodeView(node.ID), http.StatusSeeOther)
		return
	}

	userID := r.Context().Value(keys.UserID)
	var uid int64
	if idStr, ok := userID.(string); ok {
		uid, _ = strconv.ParseInt(idStr, 10, 64)
	}

	data := h.ViewService.GetCommonData(uid)
	data.Title = TitleEditNode
	data.Node = node
	data.Action = urls.NodeEdit(id)

	renderer.Render(w, web.PageNodeForm, data)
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
	http.Redirect(w, r, urls.Home(), http.StatusSeeOther)
}
