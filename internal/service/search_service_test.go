package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/turtlepavlo/event-searching/internal/domain"
	"github.com/turtlepavlo/event-searching/internal/storage"
	"go.uber.org/zap"
)

type mockSearchStore struct {
	mu sync.Mutex

	getPopularFn func(ctx context.Context, limit, offset int64) ([]storage.EventModel, error)
	searchFn     func(ctx context.Context, filter storage.SearchFilterDTO) ([]storage.EventModel, error)
	promoteFn    func(ctx context.Context, events []storage.EventModel) error

	getPopularCalls int
	searchCalls     int
	promoteCalls    int

	lastLimit  int64
	lastOffset int64

	promoteCh chan promoteCall
	searchCh  chan storage.SearchFilterDTO
}

type promoteCall struct {
	ctx    context.Context
	events []storage.EventModel
}

func newMockStore() *mockSearchStore {
	return &mockSearchStore{
		promoteCh: make(chan promoteCall, 10),
		searchCh:  make(chan storage.SearchFilterDTO, 10),
	}
}

func (m *mockSearchStore) GetPopular(ctx context.Context, limit, offset int64) ([]storage.EventModel, error) {
	m.mu.Lock()
	m.getPopularCalls++
	m.lastLimit = limit
	m.lastOffset = offset
	fn := m.getPopularFn
	m.mu.Unlock()

	if fn == nil {
		return nil, nil
	}
	return fn(ctx, limit, offset)
}

func (m *mockSearchStore) Search(ctx context.Context, filter storage.SearchFilterDTO) ([]storage.EventModel, error) {
	m.mu.Lock()
	m.searchCalls++
	fn := m.searchFn
	m.mu.Unlock()

	select {
	case m.searchCh <- filter:
	default:
	}

	if fn == nil {
		return nil, nil
	}
	return fn(ctx, filter)
}

func (m *mockSearchStore) PromoteToPopular(ctx context.Context, events []storage.EventModel) error {
	m.mu.Lock()
	m.promoteCalls++
	fn := m.promoteFn
	m.mu.Unlock()

	select {
	case m.promoteCh <- promoteCall{ctx: ctx, events: events}:
	default:
	}

	if fn == nil {
		return nil
	}
	return fn(ctx, events)
}

func TestSearchService_SearchEventsFilter_Table(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		setup       func(m *mockSearchStore)
		filter      domain.SearchFilter
		wantErr     bool
		wantLen     int
		wantPromote bool
	}{
		{
			name: "eventRepo.Search returns error -> return error, no promote",
			setup: func(m *mockSearchStore) {
				m.searchFn = func(ctx context.Context, f storage.SearchFilterDTO) ([]storage.EventModel, error) {
					return nil, errors.New("elastic down")
				}
			},
			filter:      domain.SearchFilter{},
			wantErr:     true,
			wantLen:     0,
			wantPromote: false,
		},
		{
			name: "eventRepo.Search returns empty -> ok, no promote",
			setup: func(m *mockSearchStore) {
				m.searchFn = func(ctx context.Context, f storage.SearchFilterDTO) ([]storage.EventModel, error) {
					return []storage.EventModel{}, nil
				}
			},
			filter:      domain.SearchFilter{},
			wantErr:     false,
			wantLen:     0,
			wantPromote: false,
		},
		{
			name: "eventRepo.Search returns docs -> ok, promote called async",
			setup: func(m *mockSearchStore) {
				m.searchFn = func(ctx context.Context, f storage.SearchFilterDTO) ([]storage.EventModel, error) {
					return []storage.EventModel{
						{ID: 1},
						{ID: 2},
					}, nil
				}
				m.promoteFn = func(ctx context.Context, events []storage.EventModel) error {
					return nil
				}
			},
			filter:      domain.SearchFilter{},
			wantErr:     false,
			wantLen:     2,
			wantPromote: true,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			m := newMockStore()
			tc.setup(m)

			srv := NewSearchService(m, m, zap.NewNop())

			got, err := srv.SearchEventsFilter(context.Background(), tc.filter)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Len(t, got, tc.wantLen)
			}

			if tc.wantPromote {
				select {
				case call := <-m.promoteCh:
					require.Len(t, call.events, tc.wantLen)
					_, hasDeadline := call.ctx.Deadline()
					require.False(t, hasDeadline)
				case <-time.After(500 * time.Millisecond):
					t.Fatalf("expected PromoteToPopular async call, but did not receive it")
				}
			} else {
				select {
				case <-m.promoteCh:
					t.Fatalf("PromoteToPopular should NOT be called")
				case <-time.After(150 * time.Millisecond):
				}
			}
		})
	}
}

func TestSearchService_GetPopularEvents_Table(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		limit           int64
		offset          int64
		setup           func(m *mockSearchStore)
		wantErr         bool
		wantLen         int
		wantSearchCalls int
		wantPromote     bool
	}{
		{
			name:   "redis hit -> return docs, no search, no promote",
			limit:  2,
			offset: 0,
			setup: func(m *mockSearchStore) {
				m.getPopularFn = func(ctx context.Context, limit, offset int64) ([]storage.EventModel, error) {
					return []storage.EventModel{{ID: 10}, {ID: 11}}, nil
				}
				m.searchFn = func(ctx context.Context, f storage.SearchFilterDTO) ([]storage.EventModel, error) {
					t.Fatalf("Search must not be called on redis hit")
					return nil, nil
				}
			},
			wantErr:         false,
			wantLen:         2,
			wantSearchCalls: 0,
			wantPromote:     false,
		},
		{
			name:   "redis error + empty -> fallback to search, promote warmup async",
			limit:  2,
			offset: 0,
			setup: func(m *mockSearchStore) {
				m.getPopularFn = func(ctx context.Context, limit, offset int64) ([]storage.EventModel, error) {
					return nil, errors.New("redis down")
				}
				m.searchFn = func(ctx context.Context, f storage.SearchFilterDTO) ([]storage.EventModel, error) {
					return []storage.EventModel{{ID: 1}, {ID: 2}}, nil
				}
				m.promoteFn = func(ctx context.Context, events []storage.EventModel) error { return nil }
			},
			wantErr:         false,
			wantLen:         2,
			wantSearchCalls: 1,
			wantPromote:     true,
		},
		{
			name:   "redis miss (empty, no error) -> fallback to search, search error -> return error",
			limit:  5,
			offset: 10,
			setup: func(m *mockSearchStore) {
				m.getPopularFn = func(ctx context.Context, limit, offset int64) ([]storage.EventModel, error) {
					return []storage.EventModel{}, nil
				}
				m.searchFn = func(ctx context.Context, f storage.SearchFilterDTO) ([]storage.EventModel, error) {
					return nil, errors.New("elastic down")
				}
			},
			wantErr:         true,
			wantLen:         0,
			wantSearchCalls: 1,
			wantPromote:     false,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			m := newMockStore()
			tc.setup(m)

			srv := NewSearchService(m, m, zap.NewNop())

			got, err := srv.GetPopularEvents(context.Background(), tc.limit, tc.offset)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.Len(t, got, tc.wantLen)
			}

			m.mu.Lock()
			require.Equal(t, tc.limit, m.lastLimit)
			require.Equal(t, tc.offset, m.lastOffset)
			require.Equal(t, tc.wantSearchCalls, m.searchCalls)
			m.mu.Unlock()

			if tc.wantSearchCalls > 0 {
				select {
				case f := <-m.searchCh:
					require.Equal(t, tc.limit, f.Limit)
					require.Equal(t, tc.offset, f.Offset)
				case <-time.After(200 * time.Millisecond):
					t.Fatalf("expected Search to be called with filter, but did not capture it")
				}
			}

			if tc.wantPromote {
				select {
				case call := <-m.promoteCh:
					require.Len(t, call.events, tc.wantLen)
					_, hasDeadline := call.ctx.Deadline()
					require.True(t, hasDeadline)
				case <-time.After(700 * time.Millisecond):
					t.Fatalf("expected PromoteToPopular warmup async call, but did not receive it")
				}
			} else {
				select {
				case <-m.promoteCh:
					t.Fatalf("PromoteToPopular should NOT be called")
				case <-time.After(150 * time.Millisecond):
				}
			}
		})
	}
}
