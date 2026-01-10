package service

import (
	"context"

	"github.com/turtlepavlo/event-searching/internal/storage"
	"go.uber.org/zap"
)

type SearchStore interface {
	GetPopular(ctx context.Context, limit, offset int64) ([]storage.EventDocument, error)
	Search(ctx context.Context, filter storage.SearchFilterDTO) ([]storage.EventDocument, error)
	PromoteToPopular(ctx context.Context, events []storage.EventDocument) error
}

type SearchService struct {
	repo SearchStore
	log  *zap.Logger
	conv converter
}

func NewSearchService(repo SearchStore, log *zap.Logger) *SearchService {
	return &SearchService{
		repo: repo,
		log:  log,
		conv: converter{},
	}
}
