package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/schema"
	"github.com/turtlepavlo/event-searching/internal/lib/telemetry"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

// GetEventsFilter godoc
// @Summary      Search events
// @Description  Full-text search for events using ElasticSearch.
// @Tags         events
// @Accept       json
// @Produce      json
// @Param        query         query  string  false  "Search text (name, description)"
// @Param        performer_id  query  int     false  "Filter by performer ID"
// @Param        venue_id      query  int     false  "Filter by venue ID"
// @Param        date_from     query  string  false  "Start date (RFC3339)" Format(date-time)
// @Param        date_to       query  string  false  "End date (RFC3339)" Format(date-time)
// @Param        limit         query  int     false  "Max records to return"
// @Param        offset        query  int     false  "Number of records to skip"
// @Success      200           {object}  GetEventsFilterResponse "Search results"
// @Failure      400           {string}  string  "Bad Request"
// @Failure      500           {string}  string  "Internal Server Error"
// @Router       /events/search [get]
func (hand *Handler) GetEventsFilter(write http.ResponseWriter, req *http.Request) {
	const op = "Handler.GetEventsFilter"
	var tracer = otel.Tracer("github.com/turtlepavlo/event-searching/internal/transport/http/handler")

	ctx, span := tracer.Start(req.Context(), op,
		trace.WithAttributes(
			attribute.String("http.method", req.Method),
			attribute.String("http.url", req.URL.String()),
		),
	)
	defer span.End()

	var request GetEventsFilterRequest
	var decoder = schema.NewDecoder()
	decoder.IgnoreUnknownKeys(true)

	if err := decoder.Decode(&request, req.URL.Query()); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "decode params failed")

		hand.log.Error("failed to decode search params",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
		write.WriteHeader(http.StatusBadRequest)
		return
	}

	setIf := func(cond bool, kv attribute.KeyValue) {
		if cond {
			span.SetAttributes(kv)
		}
	}
	setIf(request.Query != "", attribute.String("query.text", request.Query))
	setIf(request.PerformerID != 0, attribute.Int64("query.performer_id", request.PerformerID))

	domainFilter := hand.conv.ToDomainFilter(request)

	events, err := hand.srv.SearchEventsFilter(ctx, domainFilter)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "search service execution failed")

		hand.log.Error("failed to search events",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
		write.WriteHeader(http.StatusInternalServerError)
		return
	}

	response := hand.conv.ToEventsFilterResponse(events, int64(len(events)))

	write.Header().Set("Content-Type", "application/json")
	write.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(write).Encode(response); err != nil {
		span.RecordError(err)
		hand.log.Error("failed to encode search response",
			append([]zap.Field{zap.Error(err)}, telemetry.TraceFields(ctx)...)...,
		)
		return
	}

	hand.log.Debug("search request processed",
		append([]zap.Field{zap.Int("count", len(events))}, telemetry.TraceFields(ctx)...)...,
	)
}
