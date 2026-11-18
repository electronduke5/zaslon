package app

import (
	"sync"
	"time"
)

// After a network change (the VPN came up, Wi-Fi switched) programs could keep
// using addresses the provider's DNS handed out before the VPN, which may point
// around the tunnel or at a blocking page. The system DNS cache is flushed right
// away and once more after a few seconds, when the VPN has set its own DNS.
// No admin rights are needed; what can't be flushed that way is skipped.

const dnsFlushAgain = 3 * time.Second

var flushMu sync.Mutex
var flushTimer *time.Timer

// FlushDNSSoon flushes now and again shortly; repeated calls during a burst of
// network events collapse into one pending second flush.
func FlushDNSSoon() {
	flushMu.Lock()
	defer flushMu.Unlock()
	go flushDNS()
	if flushTimer != nil {
		flushTimer.Stop()
	} else {
		Logf("сеть изменилась: сбрасываю DNS-кэш")
	}
	flushTimer = time.AfterFunc(dnsFlushAgain, func() {
		flushDNS()
		flushMu.Lock()
		flushTimer = nil
		flushMu.Unlock()
	})
}
