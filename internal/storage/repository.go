package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/olivere/elastic/v7"
	"github.com/redis/go-redis/v9"
	"github.com/turtlepavlo/event-searching/internal/lib/telemetry"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.uber.org/zap"
)

type Repository struct {
	redis    *redis.Client
	elastic  *elastic.Client
	log      *zap.Logger
	cacheTTL time.Duration
}

func NewRepository(redis *redis.Client, elastic *elastic.Client, log *zap.Logger) *Repository {
	return &Repository{
		redis:    redis,
		elastic:  elastic,
		log:      log,
		cacheTTL: 24 * time.Hour,
	}
}

const (
	prefixPopular = "popular:ranking"
	prefixData    = "event:data:"
)

func (repo *Repository) GetPopular(ctx context.Context, limit, offset int64) ([]EventDocument, error) {
	const op = "repository.Query.GetPopular"
	tracer := otel.Tracer("repository")
	ctx, span := tracer.Start(ctx, op)
	defer span.End()

	ids, err := repo.redis.ZRevRange(ctx, prefixPopular, offset, offset+limit-1).Result()
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to get ranking")
		repo.log.Error("redis ranking fetch failed",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
		return nil, err
	}

	if len(ids) == 0 {
		return []EventDocument{}, nil
	}

	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = prefixData + id
	}

	jsonPayloads, err := repo.redis.MGet(ctx, keys...).Result()
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to mget data")
		repo.log.Error("redis mget failed",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
		return nil, err
	}

	events := make([]EventDocument, 0, len(jsonPayloads))
	for i, payload := range jsonPayloads {
		if payload == nil {
			continue
		}

		strPayload, ok := payload.(string)
		if !ok {
			continue
		}

		var doc EventDocument
		if err := json.Unmarshal([]byte(strPayload), &doc); err != nil {
			repo.log.Warn("failed to unmarshal cached event",
				zap.String("key", keys[i]),
				zap.Error(err),
			)
			continue
		}

		events = append(events, doc)
	}

	return events, nil
}

func (repo *Repository) Search(ctx context.Context, filter SearchFilterDTO) ([]EventDocument, error) {
	const op = "repository.Query.Search"
	tracer := otel.Tracer("repository")
	ctx, span := tracer.Start(ctx, op)
	defer span.End()

	query := elastic.NewBoolQuery()

	if filter.Query != "" {
		query.Must(elastic.NewMultiMatchQuery(filter.Query, "name", "info_header", "info_body").
			Fuzziness("AUTO").
			Type("best_fields"))
	}

	if filter.PerformerID != 0 {
		query.Filter(elastic.NewTermQuery("performer_id", filter.PerformerID))
	}
	if filter.VenueID != 0 {
		query.Filter(elastic.NewTermQuery("venue_id", filter.VenueID))
	}

	if !filter.DateFrom.IsZero() || !filter.DateTo.IsZero() {
		rangeQ := elastic.NewRangeQuery("date_start")
		if !filter.DateFrom.IsZero() {
			rangeQ.Gte(filter.DateFrom)
		}
		if !filter.DateTo.IsZero() {
			rangeQ.Lte(filter.DateTo)
		}
		query.Filter(rangeQ)
	}

	searchResult, err := repo.elastic.Search().
		Index("event_service.public.events").
		Query(query).
		From(int(filter.Offset)).
		Size(int(filter.Limit)).
		Do(ctx)

	if err != nil {
		if elastic.IsNotFound(err) {
			return []EventDocument{}, nil
		}

		span.RecordError(err)
		span.SetStatus(codes.Error, "elastic search failed")
		repo.log.Error("elastic search request failed",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
		return nil, err
	}

	events := make([]EventDocument, 0, len(searchResult.Hits.Hits))
	for _, hit := range searchResult.Hits.Hits {
		var doc EventDocument
		if err := json.Unmarshal(hit.Source, &doc); err != nil {
			repo.log.Error("failed to unmarshal elastic doc", zap.String("id", hit.Id))
			continue
		}
		events = append(events, doc)
	}

	return events, nil
}

func (repo *Repository) PromoteToPopular(ctx context.Context, events []EventDocument) error {
	const op = "repository.Query.PromoteToPopular"
	tracer := otel.Tracer("repository")
	ctx, span := tracer.Start(ctx, op)
	defer span.End()

	if len(events) == 0 {
		return nil
	}

	pipe := repo.redis.Pipeline()

	for _, event := range events {
		pipe.ZIncrBy(ctx, prefixPopular, 1, fmt.Sprintf("%d", event.ID))

		payload, err := json.Marshal(event)
		if err == nil {
			pipe.Set(ctx, prefixData+fmt.Sprintf("%d", event.ID), payload, repo.cacheTTL)
		}
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "redis pipeline failed")
		repo.log.Error("failed to promote events in redis",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
		return err
	}

	return nil
}
