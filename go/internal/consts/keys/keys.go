package keys

// Web / Session
const (
	SessionCookieName = "user_session"
)

// Context Keys
type ContextKey string

const (
	UserID     ContextKey = "user_id"
	Nav        ContextKey = "nav" // Renamed from Menu
	Heads      ContextKey = "heads"
	Tags       ContextKey = "tags"
	Stats      ContextKey = "stats"
	RandomNode ContextKey = "random_node"
	HeaderNode ContextKey = "header_node"
)
