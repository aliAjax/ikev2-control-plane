package adapter

import (
	"net/http/httptest"
	"testing"

	selectorapp "github.com/enterprise-labs/ikev2-control-plane/internal/selector/application"
)

func TestCurrentResponseCannotMutatePolicy(t *testing.T) {
	svc := selectorapp.NewService()
	h := Handler{Service: svc}
	h.Current(httptest.NewRecorder(), httptest.NewRequest("GET", "/selectors/current", nil))
	if got := svc.Current().Local[0].StartPort; got != 0 {
		t.Fatalf("rendering current policy changed stored selector port to %d", got)
	}
}
