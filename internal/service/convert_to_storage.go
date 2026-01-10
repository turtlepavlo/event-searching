package service

import (
	"github.com/turtlepavlo/event-searching/internal/domain"
	"github.com/turtlepavlo/event-searching/internal/storage"
)

type converter struct{}

func (c converter) toPartialDocument(event domain.Event) storage.PartialDocument {
	return storage.PartialDocument{
		ID:            event.ID,
		PerformerID:   event.PerformerID,
		VenueID:       event.VenueID,
		Name:          event.Name,
		DateStart:     event.DateStart,
		IsSoldOut:     event.IsSoldOut,
		DateSaleStart: event.DateSaleStart,
		InfoHeader:    event.InfoHeader,
		InfoBody:      event.InfoBody,
	}
}

func (c converter) toEventDocument(event domain.Event) storage.EventDocument {
	return storage.EventDocument{
		ID:            event.ID,
		PerformerID:   event.PerformerID,
		VenueID:       event.VenueID,
		Name:          event.Name,
		DateStart:     event.DateStart,
		IsSoldOut:     event.IsSoldOut,
		DateSaleStart: event.DateSaleStart,
		InfoHeader:    event.InfoHeader,
		InfoBody:      event.InfoBody,
	}
}

func (c converter) toDomain(doc storage.PartialDocument) domain.Event {
	return domain.Event{
		ID:            doc.ID,
		PerformerID:   doc.PerformerID,
		VenueID:       doc.VenueID,
		Name:          doc.Name,
		DateStart:     doc.DateStart,
		IsSoldOut:     doc.IsSoldOut,
		DateSaleStart: doc.DateSaleStart,
		InfoHeader:    doc.InfoHeader,
		InfoBody:      doc.InfoBody,
	}
}

func (c converter) toDomainEvent(doc storage.EventDocument) domain.Event {
	return domain.Event{
		ID:            doc.ID,
		PerformerID:   doc.PerformerID,
		VenueID:       doc.VenueID,
		Name:          doc.Name,
		DateStart:     doc.DateStart,
		IsSoldOut:     doc.IsSoldOut,
		DateSaleStart: doc.DateSaleStart,
		InfoHeader:    doc.InfoHeader,
		InfoBody:      doc.InfoBody,
	}
}

func (c converter) toStorageFilter(f domain.SearchFilter) storage.SearchFilterDTO {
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
