package app

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

static void request_attention(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		[NSApp requestUserAttention:NSInformationalRequest];
	});
}

// Holding a key repeats it instead of offering accents.
static void repeat_keys(void) {
	[[NSUserDefaults standardUserDefaults] registerDefaults:@{@"ApplePressAndHoldEnabled": @NO}];
}

static bool button_down(void) {
	return CGEventSourceButtonState(kCGEventSourceStateCombinedSessionState, kCGMouseButtonLeft);
}
*/
import "C"

func init() { C.repeat_keys() }

// attention lets the icon in the Dock bounce, unless the application is the
// one in use.
func attention() { C.request_attention() }

// buttonDown returns whether the button of the mouse is down.
func buttonDown() bool { return bool(C.button_down()) }
