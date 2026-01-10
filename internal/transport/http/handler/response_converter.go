package handler

import "github.com/turtlepavlo/event-searching/internal/domain"

type ResponseConverter struct{}

func NewResponseConverter() *ResponseConverter { return &ResponseConverter{} }

func (c *ResponseConverter) ToEventResponse(e domain.Event) EventResponse {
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

func (c *ResponseConverter) ToEventsResponse(events []domain.Event, count int64) GetEventsResponse {
	res := make([]EventResponse, len(events))
	for i := range events {
		res[i] = c.ToEventResponse(events[i])
	}
	return GetEventsResponse{Events: res, Count: count}
}

func (c *ResponseConverter) ToEventsFilterResponse(events []domain.Event, count int64) GetEventsFilterResponse {
	res := make([]EventResponse, len(events))
	for i := range events {
		res[i] = c.ToEventResponse(events[i])
	}
	return GetEventsFilterResponse{Events: res, Count: count}
}
