package domain

import (
	"fmt"
	"sync"
)

type Window struct {
	mu      sync.Mutex
	size    uint64
	highest uint64
	bitmap  uint64
}

func NewWindow(size uint64) *Window {
	if size > 64 {
		size = 64
	}
	return &Window{size: size}
}
func (w *Window) Accept(sequence uint64) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if sequence == 0 {
		return fmt.Errorf("sequence zero invalid")
	}
	if sequence > w.highest {
		shift := sequence - w.highest
		if shift >= w.size {
			w.bitmap = 1
		} else {
			w.bitmap = (w.bitmap << shift) | 1
		}
		w.highest = sequence
		return nil
	}
	delta := w.highest - sequence
	if delta >= w.size {
		return fmt.Errorf("sequence %d outside replay window", sequence)
	}
	mask := uint64(1) << delta
	if w.bitmap&mask != 0 {
		return fmt.Errorf("sequence %d replayed", sequence)
	}
	w.bitmap |= mask
	return nil
}
func (w *Window) Highest() uint64 { w.mu.Lock(); defer w.mu.Unlock(); return w.highest }
