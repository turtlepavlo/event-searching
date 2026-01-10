package service

import (
	"context"

	"github.com/turtlepavlo/event-searching/internal/domain"
	"github.com/turtlepavlo/event-searching/internal/lib/telemetry"
	"github.com/turtlepavlo/event-searching/internal/storage"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.uber.org/zap"
)

func (srv *SearchService) SearchEventsFilter(ctx context.Context, filter domain.SearchFilter) ([]domain.Event, error) {
	const op = "SearchService.SearchEventsFilter"
	tracer := otel.Tracer("github.com/turtlepavlo/event-searching/internal/service")
	ctx, span := tracer.Start(ctx, op)
	defer span.End()

	storageFilter := srv.conv.toStorageFilter(filter)

	docs, err := srv.repo.Search(ctx, storageFilter)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to search events")
		srv.log.Error("failed to search events",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
		return nil, err
	}

	if len(docs) > 0 {
		go func(foundDocs []storage.EventDocument) {
			bgCtx := context.Background()
			if err := srv.repo.PromoteToPopular(bgCtx, foundDocs); err != nil {
				srv.log.Warn("failed to promote search results to popular",
					zap.Error(err),
					zap.Int("count", len(foundDocs)),
				)
			}
		}(docs)
	}

	events := make([]domain.Event, len(docs))
	for i, doc := range docs {
		events[i] = srv.conv.toDomainEvent(doc)
	}

	return events, nil
}
