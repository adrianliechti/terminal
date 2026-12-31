package app

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework WebKit
#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>

// In full screen AppKit moves the toolbar into a window above the page
// and the native panes. Give the tabs a WebKit view in that toolbar so
// AppKit also takes care of revealing them, hit testing and hiding them.
@interface TerminalTitleBar : NSObject <NSWindowDelegate, WKUIDelegate, WKNavigationDelegate, WKScriptMessageHandler>
@property(weak) id<NSWindowDelegate> windowDelegate;
@property(weak) id<WKUIDelegate> uiDelegate;
@property(strong) NSTitlebarAccessoryViewController *accessory;
@property BOOL fullScreen;
@end

@implementation TerminalTitleBar

// Keep go-shell's handling of the window and the page.
- (BOOL)respondsToSelector:(SEL)selector {
    return [super respondsToSelector:selector] || [self.windowDelegate respondsToSelector:selector] ||
        [self.uiDelegate respondsToSelector:selector];
}

- (id)forwardingTargetForSelector:(SEL)selector {
    if ([self.windowDelegate respondsToSelector:selector]) return self.windowDelegate;
    if ([self.uiDelegate respondsToSelector:selector]) return self.uiDelegate;
    return [super forwardingTargetForSelector:selector];
}

- (NSApplicationPresentationOptions)window:(NSWindow *)window
       willUseFullScreenPresentationOptions:(NSApplicationPresentationOptions)options {
    return options | NSApplicationPresentationAutoHideToolbar;
}

- (void)removeBar:(NSWindow *)window {
    if (!self.accessory) return;
    NSUInteger index = [window.titlebarAccessoryViewControllers indexOfObjectIdenticalTo:self.accessory];
    if (index != NSNotFound) [window removeTitlebarAccessoryViewControllerAtIndex:index];
    self.accessory = nil;
}

- (void)update:(NSWindow *)window {
    BOOL fullScreen = (window.styleMask & NSWindowStyleMaskFullScreen) != 0;
    if (self.fullScreen == fullScreen) return;
    self.fullScreen = fullScreen;
    WKWebView *page = (WKWebView *)window.contentView;
    if (fullScreen) {
        [page evaluateJavaScript:@"window.terminalFullScreen?.(true)" completionHandler:nil];
    } else {
        // Keep the view alive until the page has taken the tabs back.
        [page evaluateJavaScript:@"window.terminalFullScreen?.(false)" completionHandler:^(id value, NSError *error) {
            if (!self.fullScreen) [self removeBar:window];
        }];
    }
}

- (void)windowChanged:(NSNotification *)note {
    [self update:note.object];
}

- (void)userContentController:(WKUserContentController *)controller
      didReceiveScriptMessage:(WKScriptMessage *)message {
    if (!message.frameInfo.mainFrame) return;
    NSWindow *window = message.webView.window;
    if ([message.body isEqual:@"ready"]) {
        // Also covers reloading while already full screen.
        [self removeBar:window];
        self.fullScreen = NO;
        [self update:window];
    } else if (self.accessory && [message.body isEqual:@"edit"]) {
        // A keyboard shortcut can rename a tab while the toolbar is hidden.
        [window makeFirstResponder:self.accessory.view];
    } else if ([message.body isEqual:@"focus"]) {
        [window makeFirstResponder:message.webView];
    } else if ([message.body isEqual:@"light"]) {
        window.appearance = [NSAppearance appearanceNamed:NSAppearanceNameAqua];
    } else if ([message.body isEqual:@"dark"]) {
        window.appearance = [NSAppearance appearanceNamed:NSAppearanceNameDarkAqua];
    } else if ([message.body isEqual:@"system"]) {
        window.appearance = nil;
    }
}

- (WKWebView *)webView:(WKWebView *)page
    createWebViewWithConfiguration:(WKWebViewConfiguration *)configuration
               forNavigationAction:(WKNavigationAction *)action
                    windowFeatures:(WKWindowFeatures *)features {
    // Only the empty document opened for the tabs belongs in the toolbar.
    NSString *url = action.request.URL.absoluteString;
    if (!self.fullScreen || self.accessory || !action.sourceFrame.mainFrame || (url.length && ![url isEqual:@"about:blank"])) {
        return [self.uiDelegate webView:page createWebViewWithConfiguration:configuration
                   forNavigationAction:action windowFeatures:features];
    }
    configuration.userContentController = [WKUserContentController new];
    WKWebView *bar = [[WKWebView alloc] initWithFrame:NSZeroRect configuration:configuration];
    bar.navigationDelegate = self;
    self.accessory = [NSTitlebarAccessoryViewController new];
    self.accessory.layoutAttribute = NSLayoutAttributeTop;
    self.accessory.view = bar;
    [page.window addTitlebarAccessoryViewController:self.accessory];
    return bar;
}

// Only the child uses this navigation delegate. A dropped URL must not
// replace the document holding the tabs.
- (void)webView:(WKWebView *)bar decidePolicyForNavigationAction:(WKNavigationAction *)action
    decisionHandler:(void (^)(WKNavigationActionPolicy))decide {
    decide(WKNavigationActionPolicyCancel);
}
@end

static void terminalTitleBar(uintptr_t handle) {
    NSWindow *window = (__bridge NSWindow *)(void *)handle;
    if (![window.contentView isKindOfClass:WKWebView.class]) return;
    WKWebView *page = (WKWebView *)window.contentView;
    TerminalTitleBar *bar = [TerminalTitleBar new];
    bar.windowDelegate = window.delegate;
    bar.uiDelegate = page.UIDelegate;
    // The page retains its handlers until go-shell closes the window.
    [page.configuration.userContentController addScriptMessageHandler:bar name:@"terminalTitleBar"];
    window.delegate = bar;
    page.UIDelegate = bar;

    // Resize normally comes first, while AppKit animates the transition.
    for (NSString *name in @[NSWindowDidResizeNotification, NSWindowDidEnterFullScreenNotification,
                             NSWindowDidExitFullScreenNotification]) {
        [NSNotificationCenter.defaultCenter addObserver:bar selector:@selector(windowChanged:) name:name object:window];
    }
}
*/
import "C"

// WindowCreated sets up the tabs in the title bar of each macOS window.
func WindowCreated(handle uintptr) {
	C.terminalTitleBar(C.uintptr_t(handle))
}
