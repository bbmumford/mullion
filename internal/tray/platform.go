package tray

// PlatformTray is the per-platform system tray implementation.
// Each platform (Win32, macOS, Linux) implements this interface.
type PlatformTray interface {
	Create() error
	SetIcon(png []byte) error
	SetTooltip(text string) error
	// SetTitle shows text beside the icon, where the platform has room for it;
	// an empty text removes it. A platform with no such place returns an error
	// wrapping errors.ErrUnsupported.
	SetTitle(text string) error
	SetMenu(menu *Menu) error
	ShowNotification(title, message string) error
	Show() error
	Hide() error
	Bounds() (x, y, w, h int)
	Run() error
	Destroy()
}

// Run blocks the current goroutine, running the platform message loop.
// On Windows this pumps Win32 messages (GetMessage/DispatchMessage).
// On macOS this runs the NSApplication run loop.
// On Linux this runs the D-Bus event loop.
// Call this from the main goroutine after Show().

// menuItemSnapshotUpdater is the race-free dispatch seam used by built-in
// platforms. It is deliberately private so snapshots cannot escape tray.
type menuItemSnapshotUpdater interface {
	updateItem(item menuItemSnapshot) error
}

// Callbacks holds event handlers set by the public API layer.
type Callbacks struct {
	OnClick       func()
	OnDoubleClick func()
	OnRightClick  func()
}
