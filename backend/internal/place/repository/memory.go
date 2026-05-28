package repository

import (
	"dianzhu/backend/internal/runtime/state"

	"dianzhu/backend/internal/place/model"
)

type MemoryRepository struct {
	store *state.Store
}

func NewMemoryRepository(store *state.Store) *MemoryRepository {
	return &MemoryRepository{
		store: store,
	}
}

func (r *MemoryRepository) ListViewport(query model.ViewportQuery) []model.Place {
	return r.store.ListViewport(query)
}

func (r *MemoryRepository) Search(query model.SearchQuery) ([]model.Place, int) {
	return r.store.Search(query)
}

func (r *MemoryRepository) SearchInsight(query model.SearchQuery, items []model.Place, total int) model.SearchInsight {
	return r.store.SearchInsight(query, items, total)
}

func (r *MemoryRepository) FindBySlugOrID(value string) (model.Place, bool) {
	return r.store.FindBySlugOrID(value)
}
