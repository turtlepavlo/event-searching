package handler

import (
	"github.com/turtlepavlo/event-searching/internal/domain"
)

type Converter struct{}

func NewConverter() *Converter {
	return &Converter{}
}

func (c *Converter) ToDomainFilter(req GetEventsFilterRequest) domain.SearchFilter {
	return domain.SearchFilter{
		Query:       req.Query,
		PerformerID: req.PerformerID,
		VenueID:     req.VenueID,
		DateFrom:    req.DateFrom,
		DateTo:      req.DateTo,
		Limit:       req.Limit,
		Offset:      req.Offset,
	}
}

func (c *Converter) ToEventResponse(e domain.Event) EventResponse {
	return EventResponse{
		ID:            e.ID,
		PerformerID:   e.PerformerID,
		VenueID:       e.VenueID,
		Name:          e.Name,
		DateStart:     e.DateStart,
		IsSoldOut:     e.IsSoldOut,
		DateSaleStart: e.DateSaleStart,
		InfoHeader:    e.InfoHeader,
		InfoBody:      e.InfoBody,
		Popularity:    e.Popularity,
	}
}

func (c *Converter) ToEventsResponse(events []domain.Event, count int64) GetEventsResponse {
	res := make([]EventResponse, len(events))
	for i, e := range events {
		res[i] = c.ToEventResponse(e)
	}
	return GetEventsResponse{
		Events: res,
		Count:  count,
	}
}

func (c *Converter) ToEventsFilterResponse(events []domain.Event, count int64) GetEventsFilterResponse {
	res := make([]EventResponse, len(events))
	for i, e := range events {
		res[i] = c.ToEventResponse(e)
	}
	return GetEventsFilterResponse{
		Events: res,
		Count:  count,
	}
}
