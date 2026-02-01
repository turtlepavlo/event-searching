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
		StartDate:     doc.StartDate,
		SoldOut:       doc.SoldOut,
		SaleStartDate: doc.SaleStartDate,
		InfoHeader:    doc.InfoHeader,
		InfoBody:      doc.InfoBody,
		Popularity:    doc.Popularity,
	}
}

func (c converteToDomain) toDomainEvents(docs []storage.EventModel) []domain.Event {
	events := make([]domain.Event, len(docs))
	for i := range docs {
		events[i] = c.toDomainEvent(docs[i])
	}
	return events
}
