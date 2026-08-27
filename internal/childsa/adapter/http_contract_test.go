package adapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	childapp "github.com/enterprise-labs/ikev2-control-plane/internal/childsa/application"
)

func TestListConcurrentRekeySnapshot(t *testing.T) {
	m := childapp.NewManager()
	if _, err := m.Create(context.Background(), nil, nil); err != nil {
		t.Fatal(err)
	}
	h := Handler{Manager: m}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			w := httptest.NewRecorder()
			h.List(w, httptest.NewRequest(http.MethodGet, "/v1/child-sas", nil))
			if w.Code != http.StatusOK {
				t.Errorf("list status=%d", w.Code)
			}
		}()
	}
	close(start)
	wg.Wait()
}
