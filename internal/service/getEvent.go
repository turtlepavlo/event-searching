package service

import (
	"context"
	"time"

	"github.com/turtlepavlo/event-searching/internal/domain"
	"github.com/turtlepavlo/event-searching/internal/lib/telemetry"
	"github.com/turtlepavlo/event-searching/internal/storage"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.uber.org/zap"
)

func (srv *SearchService) GetPopularEvents(ctx context.Context, limit, offset int64) ([]domain.Event, error) {
	const op = "SearchService.GetPopularEvents"
	tracer := otel.Tracer("github.com/turtlepavlo/event-searching/internal/service")
	ctx, span := tracer.Start(ctx, op)
	defer span.End()

	docs, err := srv.favouriteRepo.GetPopular(ctx, limit, offset)
	if err != nil {
		srv.log.Warn("redis fetch failed, falling back to elasticsearch",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
	}

	if len(docs) == 0 {
		srv.log.Info("popular events cache miss: warming up from elasticsearch",
			append([]zap.Field{zap.Int64("limit", limit)}, telemetry.TraceFields(ctx)...)...,
		)

		storageFilter := storage.SearchFilterDTO{
			Limit:  limit,
			Offset: offset,
		}

		docs, err = srv.eventRepo.Search(ctx, storageFilter)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "failed to fetch from elastic after redis miss")
			srv.log.Error("elastic search failed during warmup",
				append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
			)
			return nil, err
		}

		if len(docs) > 0 {
			go func(warmupDocs []storage.EventModel) {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()

				if pErr := srv.favouriteRepo.PromoteToPopular(ctx, warmupDocs); pErr != nil {
					srv.log.Warn("failed to warm up popular events in redis", zap.Error(pErr))
				} else {
					srv.log.Debug("redis cache warmed up successfully", zap.Int("count", len(warmupDocs)))
				}
			}(docs)
		}
	}

	events := make([]domain.Event, len(docs))
	for i := range docs {
		events[i] = srv.toDomain.toDomainEvent(docs[i])
	}

	return events, nil
}
