package service

import (
	"github.com/turtlepavlo/event-searching/internal/domain"
	"github.com/turtlepavlo/event-searching/internal/storage"
)

type converteToDomain struct{}

func (c converteToDomain) toDomainEvent(doc storage.EventModel) domain.Event {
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

func (c converteToDomain) toDomainEvents(docs []storage.EventModel) []domain.Event {
	events := make([]domain.Event, len(docs))
	for i := range docs {
		events[i] = c.toDomainEvent(docs[i])
	}
	return events
}
