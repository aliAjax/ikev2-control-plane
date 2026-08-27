package application

import (
	"fmt"
	"io"
	"sync/atomic"
)

type Metrics struct {
	Packets       atomic.Uint64
	Init          atomic.Uint64
	Auth          atomic.Uint64
	Child         atomic.Uint64
	Info          atomic.Uint64
	Errors        atomic.Uint64
	ReplayRejects atomic.Uint64
	Cookies       atomic.Uint64
	SAs           atomic.Uint64
	Children      atomic.Uint64
}

func (m *Metrics) Write(w io.Writer) {
	for _, x := range []struct {
		n string
		v uint64
	}{{"ike_packets_total", m.Packets.Load()}, {"ike_init_total", m.Init.Load()}, {"ike_auth_total", m.Auth.Load()}, {"ike_child_sa_total", m.Child.Load()}, {"ike_informationals_total", m.Info.Load()}, {"ike_errors_total", m.Errors.Load()}, {"ike_replay_rejects_total", m.ReplayRejects.Load()}, {"ike_cookies_total", m.Cookies.Load()}, {"ike_sas", m.SAs.Load()}, {"ike_child_sas", m.Children.Load()}} {
		fmt.Fprintf(w, "# TYPE %s counter\n%s %d\n", x.n, x.n, x.v)
	}
}
