// Thin C layer over Apple's CGEventTap. All logic lives in tap_darwin.go.
#include <stdbool.h>
#include <stdint.h>

bool hasAccess(void);
void requestAccess(void);

// Creates a listen-only keyboard tap on the current thread's run loop.
bool tapCreate(void);
// Re-enables the tap if macOS switched it off.
void tapKeepEnabled(void);
// Runs the current thread's run loop (delivering events) for up to `seconds`.
void runLoopFor(double seconds);

// Implemented in Go (tap_darwin.go, //export goKeyEvent); called for every key event.
// Declared here rather than via cgo's generated _cgo_export.h, which only exists
// during `go build`, so editors can resolve it.
void goKeyEvent(uint32_t eventType, uint16_t keycode, uint64_t flags);

// Hardware state, for the stuck-key safety net.
bool keyIsDown(uint16_t keycode);
uint64_t currentFlags(void);
