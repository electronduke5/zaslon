package power

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation
#include <IOKit/pwr_mgt/IOPMLib.h>
#include <IOKit/IOMessage.h>
#include <CoreFoundation/CoreFoundation.h>

extern void goPowerEvent(int kind);

static io_connect_t rootPort;

static void powerCallback(void *refCon, io_service_t service, natural_t messageType, void *messageArgument) {
	switch (messageType) {
	case kIOMessageCanSystemSleep:
		IOAllowPowerChange(rootPort, (long)messageArgument);
		break;
	case kIOMessageSystemWillSleep:
		goPowerEvent(1); // freezes the apps before we let the system go
		IOAllowPowerChange(rootPort, (long)messageArgument);
		break;
	case kIOMessageSystemHasPoweredOn:
		goPowerEvent(2);
		break;
	}
}

static int powerRun(void) {
	IONotificationPortRef port;
	io_object_t notifier;
	rootPort = IORegisterForSystemPower(NULL, &port, powerCallback, &notifier);
	if (rootPort == MACH_PORT_NULL) {
		return 0;
	}
	CFRunLoopAddSource(CFRunLoopGetCurrent(), IONotificationPortGetRunLoopSource(port), kCFRunLoopCommonModes);
	CFRunLoopRun(); // never returns
	return 1;
}
*/
import "C"

import "runtime"

var onSleep, onWake func()

//export goPowerEvent
func goPowerEvent(kind C.int) {
	switch kind {
	case 1:
		if onSleep != nil {
			onSleep()
		}
	case 2:
		if onWake != nil {
			go onWake()
		}
	}
}

func watch(willSleep, woke func()) bool {
	onSleep, onWake = willSleep, woke
	go func() {
		runtime.LockOSThread() // the run loop belongs to this thread
		C.powerRun()
	}()
	return true
}
