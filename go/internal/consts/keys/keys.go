package keys

// Web / Session
const (
	SessionCookieName = "user_session"
)

// Context Keys
type ContextKey string

const (
	UserID       ContextKey = "UserID"
	User         ContextKey = "User" // New key for User object
	Nav          ContextKey = "Nav"
	Sidebar      ContextKey = "Sidebar"
	WithComments ContextKey = "WithComments"
)
