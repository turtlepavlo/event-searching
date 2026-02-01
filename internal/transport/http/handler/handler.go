package handler

import (
	"context"

	"github.com/turtlepavlo/event-searching/internal/domain"
	"go.uber.org/zap"
)

type QueryService interface {
	GetPopularEvents(ctx context.Context, limit, offset int64) ([]domain.Event, error)
	SearchEventsFilter(ctx context.Context, filter domain.SearchFilter) ([]domain.Event, error)
}

type Handler struct {
	srv      QueryService
	log      *zap.Logger
	reqConv  *RequestConverter
	respConv *ResponseConverter
}

func New(log *zap.Logger, srv QueryService, reqConv *RequestConverter, respConv *ResponseConverter) *Handler {
	return &Handler{
		srv:      srv,
		log:      log,
		reqConv:  reqConv,
		respConv: respConv,
	}
}
