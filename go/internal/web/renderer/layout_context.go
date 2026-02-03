package renderer

import (
	"context"
	"rif/internal/consts/keys"
	"rif/internal/dto"
	"rif/internal/models"
)

// LayoutContextWrapper wraps context.Context to provide helper methods
type LayoutContextWrapper struct {
	context.Context
}

func NewLayoutContextWrapper(ctx context.Context) *LayoutContextWrapper {
	return &LayoutContextWrapper{Context: ctx}
}

func (w *LayoutContextWrapper) Build(data interface{}) interface{} {
	// Extract layout data using generic helper
	lc := dto.LayoutContext{
		Nav:        getFromContext[[]models.Classifier](w, keys.Nav),
		Heads:      getFromContext[[]models.Term](w, keys.Heads),
		Tags:       getFromContext[[]models.Term](w, keys.Tags),
		Stats:      getFromContext[map[string]int64](w, keys.Stats),
		RandomNode: getFromContext[*models.Node](w, keys.RandomNode),
		HeaderNode: getFromContext[*models.Node](w, keys.HeaderNode),
	}

	// Wrap data
	switch v := data.(type) {
	case *dto.ListPage:
		return &dto.ListPageContext{ListPage: v, LayoutContext: lc}
	case *dto.NodePage:
		return &dto.NodePageContext{NodePage: v, LayoutContext: lc}
	case *dto.FormPage:
		return &dto.FormPageContext{FormPage: v, LayoutContext: lc}
	default:
		return data
	}
}

// getFromContext safely extracts a value of type T from context
func getFromContext[T any](ctx context.Context, key interface{}) T {
	val := ctx.Value(key)
	if val != nil {
		if v, ok := val.(T); ok {
			return v
		}
	}
	var zero T
	return zero
}
