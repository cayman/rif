package renderer

import (
	"context"
	"rif/internal/consts/keys"
	"rif/internal/dto"
	"rif/internal/models"
)

// LayoutContextProvider provides access to layout data from context
type LayoutContextProvider struct {
	ctx context.Context
}

func NewLayoutContextProvider(ctx context.Context) *LayoutContextProvider {
	return &LayoutContextProvider{ctx: ctx}
}

// Methods to access data (used in templates)

func (p *LayoutContextProvider) Nav() []models.Classifier {
	return getFromContext[[]models.Classifier](p.ctx, keys.Nav)
}

func (p *LayoutContextProvider) Heads() []models.Term {
	return getFromContext[[]models.Term](p.ctx, keys.Heads)
}

func (p *LayoutContextProvider) Tags() []models.Term {
	return getFromContext[[]models.Term](p.ctx, keys.Tags)
}

func (p *LayoutContextProvider) Stats() map[string]int64 {
	return getFromContext[map[string]int64](p.ctx, keys.Stats)
}

func (p *LayoutContextProvider) RandomNode() *models.Node {
	return getFromContext[*models.Node](p.ctx, keys.RandomNode)
}

func (p *LayoutContextProvider) HeaderNode() *models.Node {
	return getFromContext[*models.Node](p.ctx, keys.HeaderNode)
}

// Context Wrappers (ViewModels)

type ListPageContext struct {
	*dto.ListPage
	*LayoutContextProvider
}

type NodePageContext struct {
	*dto.NodePage
	*LayoutContextProvider
}

type FormPageContext struct {
	*dto.FormPage
	*LayoutContextProvider
}

// Helper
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
