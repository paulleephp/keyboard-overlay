#include <ApplicationServices/ApplicationServices.h>
#include "tap_darwin.h"
#include "_cgo_export.h"

static CFMachPortRef tap;

static CGEventRef onEvent(CGEventTapProxy proxy, CGEventType type, CGEventRef event, void *info) {
    if (type == kCGEventTapDisabledByTimeout || type == kCGEventTapDisabledByUserInput) {
        CGEventTapEnable(tap, true);
        return event;
    }
    uint16_t keycode = (uint16_t)CGEventGetIntegerValueField(event, kCGKeyboardEventKeycode);
    goKeyEvent(type, keycode, CGEventGetFlags(event));
    return event;
}

bool hasAccess(void) {
    return CGPreflightListenEventAccess();
}

void requestAccess(void) {
    if (!CGPreflightListenEventAccess()) {
        CGRequestListenEventAccess();
    }
}

bool tapCreate(void) {
    CGEventMask mask = CGEventMaskBit(kCGEventKeyDown) | CGEventMaskBit(kCGEventKeyUp) |
                       CGEventMaskBit(kCGEventFlagsChanged);
    tap = CGEventTapCreate(kCGSessionEventTap, kCGHeadInsertEventTap,
                           kCGEventTapOptionListenOnly, mask, onEvent, NULL);
    if (tap == NULL) {
        return false;
    }
    CFRunLoopSourceRef source = CFMachPortCreateRunLoopSource(kCFAllocatorDefault, tap, 0);
    CFRunLoopAddSource(CFRunLoopGetCurrent(), source, kCFRunLoopCommonModes);
    CFRelease(source);
    CGEventTapEnable(tap, true);
    return true;
}

void tapKeepEnabled(void) {
    if (tap != NULL && !CGEventTapIsEnabled(tap)) {
        CGEventTapEnable(tap, true);
    }
}

void runLoopFor(double seconds) {
    CFRunLoopRunInMode(kCFRunLoopDefaultMode, seconds, false);
}

bool keyIsDown(uint16_t keycode) {
    return CGEventSourceKeyState(kCGEventSourceStateHIDSystemState, keycode);
}

uint64_t currentFlags(void) {
    return CGEventSourceFlagsState(kCGEventSourceStateHIDSystemState);
}
