package app

import "golang.org/x/sys/windows"

var procFlush = windows.NewLazySystemDLL("dnsapi.dll").NewProc("DnsFlushResolverCache")

// Same as ipconfig /flushdns, through the API, without a console window or admin rights.
func flushDNS() {
	if procFlush.Find() == nil {
		_, _, _ = procFlush.Call()
	}
}
