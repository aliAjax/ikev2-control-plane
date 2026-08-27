package infrastructure

import "sync/atomic"

type Counter struct{ next atomic.Uint64 }

func (c *Counter) Next() uint64 { return c.next.Add(1) }
