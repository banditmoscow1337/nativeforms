// Package platform defines shared desktop capabilities, lifecycle policies,
// DPI scaling helpers, clipboard and file-dialog interfaces, and the
// thread-safe [AppQueue] used by OS window adapters.
//
// Applications that target Windows, macOS, and Linux with one codebase should
// typically import [github.com/banditmoscow1337/nativeforms/platform/desktop]
// rather than OS-specific subpackages directly.
package platform
