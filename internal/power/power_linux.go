package power

import "github.com/godbus/dbus/v5"

// watch listens to systemd-logind's PrepareForSleep(true/false). Without an
// inhibitor lock logind doesn't wait for us, so the freeze races the sleep;
// the clock-jump check in the guard covers a lost race.
func watch(willSleep, woke func()) bool {
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		return false
	}
	if err := conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.login1.Manager"),
		dbus.WithMatchMember("PrepareForSleep"),
	); err != nil {
		conn.Close()
		return false
	}
	ch := make(chan *dbus.Signal, 4)
	conn.Signal(ch)
	go func() {
		for s := range ch {
			if len(s.Body) != 1 {
				continue
			}
			if start, ok := s.Body[0].(bool); ok {
				if start {
					willSleep()
				} else {
					woke()
				}
			}
		}
	}()
	return true
}
