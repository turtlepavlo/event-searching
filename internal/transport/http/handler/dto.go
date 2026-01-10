package handler

import "time"

type (
	GetEventsRequest struct {
		Limit  int64 `query:"limit" json:"limit" example:"10"`
		Offset int64 `query:"offset" json:"offset" example:"0"`
	}
	GetEventsResponse struct {
		Events []EventResponse `json:"events"`
		Count  int64           `json:"count" example:"100"`
	}
)

type (
	GetEventsFilterRequest struct {
		Query       string    `query:"query" json:"query" example:"rock concert"`
		PerformerID int64     `query:"performer_id" json:"performer_id" example:"123"`
		VenueID     int64     `query:"venue_id" json:"venue_id" example:"456"`
		DateFrom    time.Time `query:"date_from" json:"date_from" example:"2026-01-01T00:00:00Z"`
		DateTo      time.Time `query:"date_to" json:"date_to" example:"2026-12-31T23:59:59Z"`
		Limit       int64     `query:"limit" json:"limit" example:"20"`
		Offset      int64     `query:"offset" json:"offset" example:"0"`
	}

	GetEventsFilterResponse struct {
		Events []EventResponse `json:"events"`
		Count  int64           `json:"count" example:"5"`
	}
)

type EventResponse struct {
	ID            int64     `json:"id" example:"1"`
	PerformerID   int64     `json:"performer_id" example:"101"`
	VenueID       int64     `json:"venue_id" example:"202"`
	Name          string    `json:"name" example:"Grand Concert"`
	DateStart     time.Time `json:"date_start" example:"2026-05-20T19:00:00Z"`
	IsSoldOut     bool      `json:"is_sold_out" example:"false"`
	DateSaleStart time.Time `json:"date_sale_start,omitempty" example:"2026-01-01T10:00:00Z"`
	InfoHeader    string    `json:"info_header,omitempty" example:"Important Info"`
	InfoBody      string    `json:"info_body,omitempty" example:"Doors open at 18:00"`
	Popularity    int64     `json:"popularity" example:"150"`
}
