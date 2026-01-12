package service

import (
	"github.com/turtlepavlo/event-searching/internal/domain"
	"github.com/turtlepavlo/event-searching/internal/storage"
)

type converterToStorage struct{}

func (converterToStorage) toStorageFilter(f domain.SearchFilter) storage.SearchFilterDTO {
	return storage.SearchFilterDTO{
		Query:       f.Query,
		PerformerID: f.PerformerID,
		VenueID:     f.VenueID,
		DateFrom:    f.DateFrom,
		DateTo:      f.DateTo,
		Limit:       f.Limit,
		Offset:      f.Offset,
	}
}
