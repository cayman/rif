package web

// Templates (Pages)
const (
	PageLogin      = "auth/login.html"
	PageNodeList   = "node/list.html"
	PageNodeDetail = "node/detail.html"
	PageNodeForm   = "node/form.html"
)

// Template Paths & Names
const (
	TemplateLayoutBase = "templates/layouts/base.html"
	TemplatePartials   = "templates/partials/*.html"
	TemplateViewsDir   = "templates/pages"
	TemplateNameBase   = "base"      // Name of the define block in base.html
	TemplateFileBase   = "base.html" // Filename for ParseFiles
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
	PathNodeView       = "/node/%d"
	PathNodeEdit       = "/node/%d/edit"
	PathNodeDelete     = "/node/%d/delete"
	PathNodeAdd        = "/node/add"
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
	RouteNodeView       = "/{id}"
	RouteNodeEdit       = "/{id}/edit"
	RouteNodeDelete     = "/{id}/delete"
	RouteNodeAdd        = "/add"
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
)

// Messages
const (
	MsgInternalServerError = "Internal Server Error"
)
