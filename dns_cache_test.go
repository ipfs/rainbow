package main

import (
	"runtime"
	"testing"
	"time"
)

func TestCachedDNSCloseStopsGoroutine(t *testing.T) {
	// Let any background goroutines settle and measure baseline.
	runtime.GC()
	time.Sleep(10 * time.Millisecond)
	before := runtime.NumGoroutine()

	const n = 20
	caches := make([]*cachedDNS, n)
	for i := range caches {
		caches[i] = newCachedDNS(time.Hour)
	}
	for _, c := range caches {
		if err := c.Close(); err != nil {
			t.Fatalf("Close failed: %v", err)
		}
		// Calling Close multiple times should be safe.
		if err := c.Close(); err != nil {
			t.Fatalf("second Close failed: %v", err)
		}
	}

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() < before+n/2 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("cachedDNS refresher goroutines leaked after Close: before=%d after=%d", before, runtime.NumGoroutine())
}
