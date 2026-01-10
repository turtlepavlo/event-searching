package handler

import "github.com/turtlepavlo/event-searching/internal/domain"

type RequestConverter struct{}

func NewRequestConverter() *RequestConverter { return &RequestConverter{} }

func (c *RequestConverter) ToDomainFilter(req GetEventsFilterRequest) domain.SearchFilter {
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
