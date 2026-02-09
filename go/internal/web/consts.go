package web

// Templates (Pages)
const (
	PageLogin      = "auth/login.html"
	PageNodeList   = "node/list.html"
	PageNodeDetail = "node/detail.html"
	PageNodeForm   = "node/form.html"
)

// Template Paths
const (
	TemplateLayoutBase = "templates/layouts/base.html"
	TemplatePartials   = "templates/partials/*.html"
	TemplateViewsDir   = "templates/pages"
	TemplateNameBase   = "base"
	TemplateFileBase   = "base.html"
)

// Static Config
const (
	StaticDir = "public"
)

var (
	StaticSubDirs = []string{"css", "js", "image", "pic", "calendar", "font"}
)

// URL Paths (for fmt.Sprintf)
const (
	PathNodeDetail     = "/node/%d" // Changed from View to Detail
	PathNodeEdit       = "/node/%d/edit"
	PathNodeDelete     = "/node/%d/delete"
	PathNodeAdd        = "/node/add"
	PathNodeComment    = "/node/%d/comment"
	PathTermView       = "/term/%d"
	PathClassifierView = "/classifier/%d"
	PathLogin          = "/login"
	PathLogout         = "/logout"
	PathSearch         = "/search"
	PathHome           = "/"
	PathFeed           = "/feed"
)

// Router Patterns (for chi)
const (
	RouteTermView       = "/term/{id}"
	RouteClassifierView = "/classifier/{id}"
	RouteNodeGroup      = "/node"
	RouteNodeDetail     = "/{id}" // Changed from View to Detail
	RouteNodeEdit       = "/{id}/edit"
	RouteNodeDelete     = "/{id}/delete"
	RouteNodeAdd        = "/add"
	RouteNodeComment    = "/{id}/comment"
)

// Content Types
const (
	ContentTypeHTML = "text/html; charset=utf-8"
	ContentTypeXML  = "application/xml"
	ContentTypeJSON = "application/json"
)

// Headers
const (
	HeaderContentType = "Content-Type"
	HeaderXCache      = "X-Cache"
)

// Cache Status
const (
	CacheHit = "HIT"
)
