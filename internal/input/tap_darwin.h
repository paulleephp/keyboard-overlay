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

// Hardware state, for the stuck-key safety net.
bool keyIsDown(uint16_t keycode);
uint64_t currentFlags(void);
