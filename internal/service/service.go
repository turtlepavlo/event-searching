package service

import (
	"context"

	"github.com/turtlepavlo/event-searching/internal/storage"
	"go.uber.org/zap"
)

type FavouriteStore interface {
	GetPopular(ctx context.Context, limit, offset int64) ([]storage.EventModel, error)
	PromoteToPopular(ctx context.Context, events []storage.EventModel) error
}

type SearchRepo interface {
	Search(ctx context.Context, filter storage.SearchFilterDTO) ([]storage.EventModel, error)
}

type SearchService struct {
	favouriteRepo FavouriteStore
	eventRepo     SearchRepo
	log           *zap.Logger
	toDomain      converteToDomain
	toStore       converterToStorage
}

func NewSearchService(favouriteRepo FavouriteStore, eventRepo SearchRepo, log *zap.Logger) *SearchService {
	return &SearchService{
		favouriteRepo: favouriteRepo,
		eventRepo:     eventRepo,
		log:           log,
		toDomain:      converteToDomain{},
		toStore:       converterToStorage{},
	}
}
