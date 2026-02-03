package renderer

import (
	"context"
	"rif/internal/consts/keys"
	"rif/internal/dto"
	"rif/internal/models"
)

// LayoutProvider provides access to layout data from context
type LayoutProvider struct {
	ctx context.Context
}

func NewLayoutProvider(ctx context.Context) *LayoutProvider {
	return &LayoutProvider{ctx: ctx}
}

// Methods to access data (used in templates)

func (p *LayoutProvider) Nav() []models.Classifier {
	return getFromContext[[]models.Classifier](p.ctx, keys.Nav)
}

func (p *LayoutProvider) Heads() []models.Term {
	return getFromContext[[]models.Term](p.ctx, keys.Heads)
}

func (p *LayoutProvider) Tags() []models.Term {
	return getFromContext[[]models.Term](p.ctx, keys.Tags)
}

func (p *LayoutProvider) Stats() map[string]int64 {
	return getFromContext[map[string]int64](p.ctx, keys.Stats)
}

func (p *LayoutProvider) RandomNode() *models.Node {
	return getFromContext[*models.Node](p.ctx, keys.RandomNode)
}

func (p *LayoutProvider) HeaderNode() *models.Node {
	return getFromContext[*models.Node](p.ctx, keys.HeaderNode)
}

// Context Wrappers (ViewModels)

type ListPageContext struct {
	*dto.ListPage
	*LayoutProvider
}

type NodePageContext struct {
	*dto.NodePage
	*LayoutProvider
}

type FormPageContext struct {
	*dto.FormPage
	*LayoutProvider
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
