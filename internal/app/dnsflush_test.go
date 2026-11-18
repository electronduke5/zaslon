package app

import (
	"testing"
	"time"
)

func TestFlushDNSSoonCollapsesBursts(t *testing.T) {
	for i := 0; i < 5; i++ {
		FlushDNSSoon() // a burst of route-socket events
	}
	flushMu.Lock()
	pending := flushTimer != nil
	flushMu.Unlock()
	if !pending {
		t.Fatal("no second flush scheduled")
	}
	time.Sleep(10 * time.Millisecond)
}
