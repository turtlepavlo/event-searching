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

type FavouriteRepo struct {
	redis    *redis.Client
	log      *zap.Logger
	cacheTTL time.Duration
}

func NewFavouriteRepo(redis *redis.Client, log *zap.Logger, cacheTTL time.Duration) *FavouriteRepo {
	return &FavouriteRepo{
		redis:    redis,
		log:      log,
		cacheTTL: cacheTTL,
	}
}

type EventRepo struct {
	elastic *elastic.Client
	log     *zap.Logger
}

func NewEventRepo(elastic *elastic.Client, log *zap.Logger) *EventRepo {
	return &EventRepo{
		elastic: elastic,
		log:     log,
	}
}

const (
	prefixPopular = "popular:ranking"
	prefixData    = "event:data:"
)

func (repo *FavouriteRepo) GetPopular(ctx context.Context, limit, offset int64) ([]EventModel, error) {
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
		return []EventModel{}, nil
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

	events := make([]EventModel, 0, len(jsonPayloads))
	for i, payload := range jsonPayloads {
		if payload == nil {
			continue
		}

		strPayload, ok := payload.(string)
		if !ok {
			continue
		}

		var doc EventModel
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

func (repo *EventRepo) Search(ctx context.Context, filter SearchFilterDTO) ([]EventModel, error) {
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
			return []EventModel{}, nil
		}

		span.RecordError(err)
		span.SetStatus(codes.Error, "elastic search failed")
		repo.log.Error("elastic search request failed",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
		return nil, err
	}

	events := make([]EventModel, 0, len(searchResult.Hits.Hits))
	for _, hit := range searchResult.Hits.Hits {
		var doc EventModel
		if err := json.Unmarshal(hit.Source, &doc); err != nil {
			repo.log.Error("failed to unmarshal elastic doc", zap.String("id", hit.Id))
			continue
		}
		events = append(events, doc)
	}

	return events, nil
}

func (repo *FavouriteRepo) PromoteToPopular(ctx context.Context, events []EventModel) error {
	const op = "repository.Query.PromoteToPopular"
	tracer := otel.Tracer("repository")
	ctx, span := tracer.Start(ctx, op)
	defer span.End()

	if len(events) == 0 {
		return nil
	}

	pipe := repo.redis.Pipeline()

	for i := range events {
		event := events[i]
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
