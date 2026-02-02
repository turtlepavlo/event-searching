package service

import (
	"github.com/turtlepavlo/event-searching/internal/domain"
	"github.com/turtlepavlo/event-searching/internal/storage"
	sqlc "github.com/turtlepavlo/event-searching/internal/storage/postgres/sqlc"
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

func (c converterToStorage) toCreateCommentParams(in domain.UpsertComment) sqlc.CreateCommentParams {
	return sqlc.CreateCommentParams{
		EventID:      in.EventID,
		UserID:       in.UserID,
		Nick:         in.Nick,
		Text:         in.Text,
		RatingTenths: in.Rating,
	}
}

func (c converterToStorage) toListCommentsParams(in domain.ListComments) sqlc.ListCommentsByEventParams {
	return sqlc.ListCommentsByEventParams{
		EventID:    in.EventID,
		PageOffset: in.Offset,
		PageLimit:  in.Limit,
	}
}
