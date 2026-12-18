//go:build (darwin && !ios) || windows || (linux && !android)

package app

// SetupHidden creates the window without showing it, for an application that
// shows something else first, such as a tray icon: window.Activate (in
// native/ext/window) shows the window and window.Hide takes it away again,
// keeping its state. On macOS the application then has no Dock icon or menu
// bar of its own (the accessory policy). Call before Run.
func SetupHidden() {
	setupHiddenBackend()
}
