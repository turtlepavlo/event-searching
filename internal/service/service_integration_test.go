package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/olivere/elastic/v7"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/turtlepavlo/event-searching/internal/storage"
	"go.uber.org/zap"
)

func TestSearchService_GetPopularEvents_Warmup_Integration(t *testing.T) {
	t.Parallel()

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			_, _ = io.ReadAll(r.Body)
			_ = r.Body.Close()
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(esSearchResponse(`{"id":101}`, `{"id":102}`)))
	}))
	defer srv.Close()

	es, err := elastic.NewClient(
		elastic.SetURL(srv.URL),
		elastic.SetSniff(false),
		elastic.SetHealthcheck(false),
	)
	require.NoError(t, err)

	repo := storage.NewRepository(rdb, es, zap.NewNop())
	svc := NewSearchService(repo, zap.NewNop())

	events, err := svc.GetPopularEvents(context.Background(), 2, 0)
	require.NoError(t, err)
	require.Len(t, events, 2)

	deadline := time.Now().Add(1 * time.Second)
	for {
		got, gErr := repo.GetPopular(context.Background(), 2, 0)
		if gErr == nil && len(got) == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("warmup did not populate redis in time (last err=%v, last len=%d)", gErr, len(got))
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func esSearchResponse(sources ...string) string {
	body := `{"took":1,"timed_out":false,"hits":{"total":{"value":2,"relation":"eq"},"max_score":1.0,"hits":[`
	for i, src := range sources {
		if i > 0 {
			body += ","
		}
		body += `{"_index":"event_service.public.events","_type":"_doc","_id":"` + string(rune('0'+i+1)) + `","_score":1.0,"_source":` + src + `}`
	}
	body += `]}}`
	return body
}
