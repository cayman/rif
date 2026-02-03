package keys

// Web / Session
const (
	SessionCookieName = "user_session"
)

// Context Keys
type ContextKey string

const (
	UserID     ContextKey = "user_id"
	Menu       ContextKey = "menu"
	Heads      ContextKey = "heads"
	Tags       ContextKey = "tags"
	Stats      ContextKey = "stats"
	RandomNode ContextKey = "random_node"
)
