package app

import "os/exec"

// macOS flushes mDNSResponder's cache itself when the DNS servers change
// (killall -HUP would need root); dscacheutil clears the rest without it.
func flushDNS() { _ = exec.Command("/usr/bin/dscacheutil", "-flushcache").Run() }
