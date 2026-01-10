package storage

import "time"

type EventDocument struct {
	ID            int64     `json:"id"`
	PerformerID   int64     `json:"performer_id"`
	VenueID       int64     `json:"venue_id"`
	Name          string    `json:"name"`
	DateStart     time.Time `json:"date_start"`
	IsSoldOut     bool      `json:"is_sold_out"`
	DateSaleStart time.Time `json:"date_sale_start,omitempty"`
	InfoHeader    string    `json:"info_header,omitempty"`
	InfoBody      string    `json:"info_body,omitempty"`
}

type PartialDocument struct {
	ID            int64     `json:"id"`
	PerformerID   int64     `json:"performer_id,omitempty"`
	VenueID       int64     `json:"venue_id,omitempty"`
	Name          string    `json:"name,omitempty"`
	DateStart     time.Time `json:"date_start,omitempty"`
	IsSoldOut     bool      `json:"is_sold_out,omitempty"`
	DateSaleStart time.Time `json:"date_sale_start,omitempty"`
	InfoHeader    string    `json:"info_header,omitempty"`
	InfoBody      string    `json:"info_body,omitempty"`
}

type SearchFilterDTO struct {
	Query       string
	PerformerID int64
	VenueID     int64
	DateFrom    time.Time
	DateTo      time.Time
	Limit       int64
	Offset      int64
}
