package adapter

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	saapp "github.com/enterprise-labs/ikev2-control-plane/internal/sa/application"
	sa "github.com/enterprise-labs/ikev2-control-plane/internal/sa/domain"
)

func TestListNeverPublishesDeletedAsAuthenticated(t *testing.T) {
	m := saapp.NewManager(4)
	if _, err := m.New(context.Background(), 13, "peer-c"); err != nil {
		t.Fatal(err)
	}
	if err := m.Delete(context.Background(), 13); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	Handler{Manager: m}.List(w, httptest.NewRequest("GET", "/sas", nil))
	var got []sa.Snapshot
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].State != sa.Deleted {
		t.Fatalf("management snapshot exposed wrong terminal state: %#v", got)
	}
}
