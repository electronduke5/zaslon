// Package power tells when the computer is about to sleep and when it woke up.
//
// WillSleep runs synchronously before the OS is allowed to sleep, so it can
// freeze apps in time; keep it quick (macOS waits up to 30 s, then sleeps anyway).
// Where the OS reports nothing, the guard still notices a wake by the clock jump.
package power

// Watch starts delivering events; it returns false if the OS gives none.
func Watch(willSleep, woke func()) bool { return watch(willSleep, woke) }
