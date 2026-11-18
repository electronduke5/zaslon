package app

import "os/exec"

// systemd-resolved's cache; without resolved there is no system cache to flush.
func flushDNS() {
	if p, err := exec.LookPath("resolvectl"); err == nil {
		_ = exec.Command(p, "flush-caches").Run()
	}
}
