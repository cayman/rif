package keys

// Web / Session
const (
	SessionCookieName = "user_session"
)

// Context Keys
type ContextKey string

const (
	UserID  ContextKey = "UserID"
	Nav     ContextKey = "Nav"
	Sidebar ContextKey = "Sidebar"
)
