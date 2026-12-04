// Package appicon renders the icon of an installed app as a PNG, so the panel
// can show the real icons of the apps on this computer (macOS only).
package appicon

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>
#include <stdlib.h>

static void *iconPNG(const char *path, int size, int *outLen) {
	@autoreleasepool {
		NSString *p = [NSString stringWithUTF8String:path];
		if (![[NSFileManager defaultManager] fileExistsAtPath:p]) return NULL;
		NSImage *img = [[NSWorkspace sharedWorkspace] iconForFile:p];
		if (!img) return NULL;
		NSBitmapImageRep *rep = [[NSBitmapImageRep alloc] initWithBitmapDataPlanes:NULL
			pixelsWide:size pixelsHigh:size bitsPerSample:8 samplesPerPixel:4 hasAlpha:YES isPlanar:NO
			colorSpaceName:NSDeviceRGBColorSpace bytesPerRow:0 bitsPerPixel:0];
		NSGraphicsContext *ctx = [NSGraphicsContext graphicsContextWithBitmapImageRep:rep];
		if (!ctx) return NULL;
		[NSGraphicsContext saveGraphicsState];
		[NSGraphicsContext setCurrentContext:ctx];
		ctx.imageInterpolation = NSImageInterpolationHigh;
		[img drawInRect:NSMakeRect(0, 0, size, size) fromRect:NSZeroRect operation:NSCompositingOperationCopy fraction:1.0];
		[NSGraphicsContext restoreGraphicsState];
		NSData *d = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
		if (!d) return NULL;
		*outLen = (int)d.length;
		void *buf = malloc(d.length);
		memcpy(buf, d.bytes, d.length);
		return buf;
	}
}
*/
import "C"

import (
	"errors"
	"unsafe"
)

// PNG draws the icon of the app (or any file) at path, size×size pixels.
func PNG(path string, size int) ([]byte, error) {
	cp := C.CString(path)
	defer C.free(unsafe.Pointer(cp))
	var n C.int
	buf := C.iconPNG(cp, C.int(size), &n)
	if buf == nil {
		return nil, errors.New("no icon")
	}
	defer C.free(buf)
	return C.GoBytes(buf, n), nil
}
