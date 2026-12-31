//go:build darwin && terminal_live

package livetest

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework WebKit
#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>

// Keep all events inside the test application.
static __weak NSWindow *window;

static void watchWindow(uintptr_t handle) {
    window = (__bridge NSWindow *)(void *)handle;
}

// The layout can change before AppKit accepts input in the new Space.
static bool toggle(void) {
    dispatch_semaphore_t ready = dispatch_semaphore_create(0);
    dispatch_async(dispatch_get_main_queue(), ^{
        NSString *event = window.styleMask & NSWindowStyleMaskFullScreen ?
            NSWindowDidExitFullScreenNotification : NSWindowDidEnterFullScreenNotification;
        NSNotificationCenter *center = NSNotificationCenter.defaultCenter;
        __block id token = [center addObserverForName:event object:window queue:nil usingBlock:^(NSNotification *note) {
            [NSNotificationCenter.defaultCenter removeObserver:token];
            token = nil;
            dispatch_semaphore_signal(ready);
        }];
        [window toggleFullScreen:nil];
    });
    return dispatch_semaphore_wait(ready, dispatch_time(DISPATCH_TIME_NOW, 8 * NSEC_PER_SEC)) == 0;
}

static bool toolbar(bool light, bool visible) {
    __block bool matches = false;
    dispatch_sync(dispatch_get_main_queue(), ^{
        NSButton *button = [window standardWindowButton:NSWindowZoomButton];
        NSView *bar = window.titlebarAccessoryViewControllers.firstObject.view;
        if (!bar || bar.window != button.window || bar.window == window) return;
        if (!NSEqualRects(window.contentLayoutRect, window.contentView.bounds)) return;
        // Tabs must fit on the controls' row without covering the buttons.
        NSRect tabs = [bar convertRect:bar.bounds toView:nil];
        NSRect zoom = [button convertRect:button.bounds toView:nil];
        if (NSIsEmptyRect(tabs) || NSIntersectsRect(tabs, zoom) ||
            NSMidY(zoom) < NSMinY(tabs) || NSMidY(zoom) > NSMaxY(tabs)) return;
        NSArray *themes = @[NSAppearanceNameAqua, NSAppearanceNameDarkAqua];
        for (NSView *view in @[bar, button]) {
            if (![[view.effectiveAppearance bestMatchFromAppearancesWithNames:themes] isEqual:themes[light ? 0 : 1]]) return;
        }
        bool shown = NSIntersectsRect(window.frame, bar.window.frame) && bar.window.alphaValue > 0;
        matches = visible == shown;
    });
    return matches;
}

static bool evaluate(bool inBar, const char *expression) {
    NSString *script = @(expression);
    dispatch_semaphore_t ready = dispatch_semaphore_create(0);
    __block bool ok = false;
    dispatch_async(dispatch_get_main_queue(), ^{
        NSView *view = inBar ? window.titlebarAccessoryViewControllers.firstObject.view : window.contentView;
        if (![view isKindOfClass:WKWebView.class]) {
            dispatch_semaphore_signal(ready);
            return;
        }
        [(WKWebView *)view evaluateJavaScript:script completionHandler:^(id result, NSError *error) {
            ok = !error && [result isEqual:@YES];
            dispatch_semaphore_signal(ready);
        }];
    });
    return !dispatch_semaphore_wait(ready, dispatch_time(DISPATCH_TIME_NOW, 2 * NSEC_PER_SEC)) && ok;
}
*/
import "C"

import "unsafe"

func watch(handle uintptr) { C.watchWindow(C.uintptr_t(handle)) }
func toggle() bool         { return bool(C.toggle()) }
func toolbar(light, visible bool) bool {
	return bool(C.toolbar(C.bool(light), C.bool(visible)))
}

func evaluate(inBar bool, script string) bool {
	s := C.CString(script)
	defer C.free(unsafe.Pointer(s))
	return bool(C.evaluate(C.bool(inBar), s))
}
