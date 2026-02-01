package handlers

import (
	"net/http"
	"rif/internal/models"
	"rif/internal/renderer"
	"rif/internal/utils"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	pageStr := r.URL.Query().Get("page")
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	limit := 10

	terms := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}
	nodes, total, err := h.NodeService.GetNodesPaginated(terms, page, limit)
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
	data.Title = "Риф Закиров - Стихи"
	data.Headline = "Новые стихи"
	data.Nodes = nodes
	data.Page = page
	data.TotalPages = int((total + int64(limit) - 1) / int64(limit))
	data.Paginator = utils.MakePaginator(page, data.TotalPages)

	renderer.Render(w, "node/list.html", data)
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	pageStr := r.URL.Query().Get("page")
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	limit := 10

	nodes, total, err := h.NodeService.SearchNodes(query, page, limit)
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
	data.Title = "Поиск: " + query
	data.Headline = "Результаты поиска: " + query
	data.Nodes = nodes
	data.Page = page
	data.TotalPages = int((total + int64(limit) - 1) / int64(limit))
	data.Paginator = utils.MakePaginator(page, data.TotalPages)

	renderer.Render(w, "node/list.html", data)
}

func (h *Handler) NodeView(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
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

	userID := r.Context().Value("user_id")
	var uid int64
	if idStr, ok := userID.(string); ok {
		uid, _ = strconv.ParseInt(idStr, 10, 64)
	}

	data := h.ViewService.GetCommonData(uid)
	data.Title = node.Title
	data.Node = node
	data.Next = next
	data.Prev = prev

	renderer.Render(w, "node/detail.html", data)
}

func (h *Handler) NodeCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}

		node := &models.Node{
			Title:  r.FormValue("title"),
			Text:   r.FormValue("text"),
			TypeID: 1,
		}

		if err := h.NodeService.CreateNode(node); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/node/"+strconv.FormatInt(node.ID, 10), http.StatusSeeOther)
		return
	}

	userID := r.Context().Value("user_id")
	var uid int64
	if idStr, ok := userID.(string); ok {
		uid, _ = strconv.ParseInt(idStr, 10, 64)
	}

	data := h.ViewService.GetCommonData(uid)
	data.Title = "Добавить стих"
	data.Action = "/node/add"

	renderer.Render(w, "node/form.html", data)
}

func (h *Handler) NodeEdit(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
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

		node.Title = r.FormValue("title")
		node.Text = r.FormValue("text")

		if err := h.NodeService.UpdateNode(node); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/node/"+strconv.FormatInt(node.ID, 10), http.StatusSeeOther)
		return
	}

	userID := r.Context().Value("user_id")
	var uid int64
	if idStr, ok := userID.(string); ok {
		uid, _ = strconv.ParseInt(idStr, 10, 64)
	}

	data := h.ViewService.GetCommonData(uid)
	data.Title = "Редактировать"
	data.Node = node
	data.Action = "/node/" + strconv.FormatInt(id, 10) + "/edit"

	renderer.Render(w, "node/form.html", data)
}

func (h *Handler) NodeDelete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if err := h.NodeService.DeleteNode(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
