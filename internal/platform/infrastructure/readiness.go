package infrastructure

import "sync/atomic"

type Readiness struct{ value atomic.Bool }

func (r *Readiness) Set(v bool)  { r.value.Store(v) }
func (r *Readiness) Ready() bool { return r.value.Load() }
