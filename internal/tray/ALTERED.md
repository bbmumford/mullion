# Altered source: systray's internal package

This directory is an altered version of **systray**'s `internal` package: the
tray builder and the platform code under it. It is not the original software.
systray's root package is [`../../shell`](../../shell/ALTERED.md).

- Project: <https://github.com/gogpu/systray>, module `github.com/gogpu/systray`
- Merged: commit `732654fe9ab62c537dbffadea7d41c6bf67d675e` (2026-11-11)
- Copyright (c) 2026 Andrey Kolkov and GoGPU Contributors, under the MIT
  licence, whose text is [`LICENSE`](LICENSE) beside this file and
  [`../../licenses/LICENSE.systray`](../../licenses/LICENSE.systray)

systray's authors did not write the alterations described here and are not
responsible for them.

## How it was altered

1. **Module and package.** `package internal` became `package tray`, with its
   imports rewritten onto `github.com/bbmumford/mullion/internal/tray`.
2. **The macOS Objective-C layer moved from goffi to purego.** `darwin/objc.go`
   was rewritten onto purego with the same API, and the callbacks in
   `platform_darwin.go` moved with it. The rest of the module calls the system
   through purego, and a binary holding both FFI libraries does not link without
   cgo: each carries its own `fakecgo`, and their two `_cgo_init` definitions
   collide. goffi is no longer a dependency. `darwin/objc_test.go`,
   `darwin/helpers_darwin_test.go` and `darwin/size_darwin_test.go` are new tests
   of that layer.
3. **Retains and releases.** `platform_darwin.go` retains the status item and its
   button across autorelease pools, where the original kept bare addresses, and
   releases the images, strings and menus it hands to AppKit once AppKit holds
   its own reference.
4. **Tray bounds on macOS.** `Bounds` reads the frame of the status item's
   window, where the original returned zeros.
5. **Notifications on macOS** return an error naming the cause when the process
   is not in an `.app` bundle (`darwin.Bundled`), before any notification call
   is made. macOS delivers nothing for an unbundled process, and the newer
   `UNUserNotificationCenter` answers one with an Objective-C exception that
   ends the process, so the check stands in front of whichever API is called.
6. **Thread pinning** moved out of `init.go` to `../mainthread`, which pins the
   main thread once for every surface in the process.
7. **Win32 bindings.** The window plumbing and menu entry points in
   `platform_windows.go` and its test come from `../win32`, shared with the
   main-thread wake and the menu bar.
8. **Targets with no notification area.** `platform_unsupported.go` reports
   `errors.ErrUnsupported` on targets built with none of the `darwin`, `linux`
   and `windows` build tags.

What systray had that was not carried is listed in
[`../../shell/ALTERED.md`](../../shell/ALTERED.md).

9. **Changed in mullion since the merge.** The macOS tests read Objective-C
   addresses through `cPointer`, which go vet's unsafeptr check accepts. The
   pointer-based `MenuItemUpdater` seam (`MenuItem.SetUpdater`,
   `SetMenuUpdater`) is removed; every platform updates items through the
   snapshot seam `Tray.SetMenu` wires. The darwin tests' TestMain holds the main
   goroutine on the main thread and runs what a test hands to `onMain` there
   (`darwin/main_darwin_test.go`); the event test makes its AppKit calls through
   it, since `nextEventMatchingMask` ends the process on any other thread. Menu
   items carry an icon size and a text style (`menu.go`): macOS draws the icon
   at that height and the label as an attributed title, Linux sends the icon
   scaled to it (`iconscale.go`), and Windows menus show item icons, as 32-bit
   DIB sections the tray frees with the menu. `SetTitle` shows text beside the
   icon (the status bar button's title on macOS, the Ayatana label on Linux) and
   reports `ErrUnsupported` on Windows. The darwin tests' TestMain holds the
   main thread for the status item tests (`main_darwin_test.go`,
   `title_darwin_test.go`, `menustyle_darwin_test.go`).

## The files

Each file compared with its counterpart at the merged commit, after item 1 is
applied to the upstream text:

| | files |
|---|---:|
| unchanged | 0 |
| item 1 only | 2 |
| changed further | 11 |
| added for mullion | 10 |
| **total** | **23** |

The counts leave out this file and `LICENSE`.

Changed further:

- `darwin/objc.go` (item 2)
- `init.go` (item 6)
- `platform_darwin.go` (items 2 to 5)
- `platform_windows.go`, `platform_windows_test.go` (item 7)
- `tray_test.go` (one comment)

Added for mullion:

- `darwin/helpers_darwin_test.go`, `darwin/objc_test.go`,
  `darwin/size_darwin_test.go` (item 2)
- `platform_unsupported.go` (item 8)

Changed further since the merge (item 9):

- `menu.go`, `menu_test.go`, `platform.go`, `platform_darwin.go`,
  `platform_linux.go`, `platform_windows.go`, `tray.go`, `tray_test.go`

Added for mullion since the merge (item 9):

- `darwin/main_darwin_test.go`, `iconscale.go`, `iconscale_test.go`,
  `main_darwin_test.go`, `menustyle_darwin_test.go`, `title_darwin_test.go`
