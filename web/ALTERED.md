# Altered source: glaze

This directory is an altered version of **glaze**. It is not the original
software.

- Project: <https://github.com/crgimenes/glaze>, module `github.com/crgimenes/glaze`
- Merged: commit `f07fcba9e1805dbd739ace8fa94337f8fd75b50b` (2026-11-16)
- Copyright (c) 2025 Adam Bouqdib (original go-webview base), Copyright (c) 2026
  crgimenes, under the MIT licence, whose text is [`LICENSE`](LICENSE) beside
  this file and [`../licenses/LICENSE.glaze`](../licenses/LICENSE.glaze)

glaze's authors did not write the alterations described here and are not
responsible for them. glaze's `menu` package is
[`../internal/menubar`](../internal/menubar/ALTERED.md).

## How it was altered

1. **Module and package.** Import paths moved from `github.com/crgimenes/glaze`
   to `github.com/bbmumford/mullion/web`, `package glaze` became `package web`,
   and the `menu` import became `../internal/menubar`.
2. **One main thread for the module.** Work posted to the main thread goes
   through `../internal/mainthread` (libdispatch's main queue on macOS, GLib's
   idle source on Linux), and the "am I on the UI thread" checks answer from it:
   on Windows, where no WebView has recorded its own UI thread, the answer is
   the thread `internal/mainthread` pinned. `webview_darwin.go` takes its
   selector, class, string and autorelease-pool helpers from `../internal/objc`.
3. **Dialogs without a WebView.** The macOS open and save panel presenters in
   `dialog_darwin.go` were split so they run with no WebView; `filedialog*.go`
   adds open, save and folder dialogs parented to any window handle, and
   `question*.go` a yes/no prompt. `../dialog` uses both for the Go-drawn and the
   WebView surface alike.
4. **Living under another surface's loop.** `pump_linux.go` gives GTK's main
   context a non-blocking turn; mullion's runtime calls it each frame while a
   WebView window is open under the Go-drawn window's loop on Linux.
   `pump_other.go` is the empty counterpart elsewhere.
5. **Targets with no WebView.** `webview_unsupported.go` reports
   `errors.ErrUnsupported` on targets built with none of the `darwin`, `linux`
   and `windows` build tags, js/wasm among them.
6. **Package documentation** in `doc.go`, and a `README.md` written for this
   package in place of glaze's.
7. **Not carried.** glaze's `README.md`, `examples/`, `imgs/`, `editor/` and its
   scenario test (the line of `webview_darwin_test.go` that ran it went with
   it), `Makefile`, `CONTRIBUTING.md`, `.github/`, `go.mod` and `go.sum`.
   glaze's `LICENSE` is carried unchanged, beside this file and as
   [`../licenses/LICENSE.glaze`](../licenses/LICENSE.glaze).

8. **Changed in mullion since the merge.** go vet's unsafeptr check passes:
   `question_linux.go` reads GLib's strings with the WebView's own `cstr`. Tests
   no longer depend on the machine: the media-origin scenario starts its servers
   once both are set up, the local-page scenario links its other stylesheet from
   `testdata/`, and the raise scenario requires Raise to ask for activation and,
   wherever the window server grants a direct activation from the background, to
   activate the application and make the window key. The GUI scenarios wait for
   what they are owed (a page's report, a callback, a window reaching a state)
   until shortly before the test binary's `-timeout` (`untilTestDeadline` in
   `testdeadline_test.go`) instead of a fixed number of seconds; a guard test
   there refuses a fixed limit of five seconds or more, only the activation
   probe keeps one (its running out means a skip), and a report that reaches its
   scenario sixteen seconds after the page sends it is waited for
   (`slowreport_test.go`). WebView windows take `Undecorated`, `Overlay`,
   `Quiet` and `Centered` (`windowstyle.go` and each platform's webview file; on
   macOS a `GlazeWebWindow` subclass of NSWindow can become key without a title
   bar), and `WebView` gains `MoveTo` and `Position`, in the coordinates
   `shell.Tray.Bounds` reports; under GTK 4 and Wayland placement returns
   `ErrUnsupported` (`windowstyle_darwin_test.go`).

## The files

Each file compared with its counterpart at the merged commit, after item 1 is
applied to the upstream text:

| | files |
|---|---:|
| unchanged | 1 |
| item 1 only | 30 |
| changed further | 30 |
| added for mullion | 20 |
| **total** | **81** |

The counts leave out this file and `LICENSE`.

Changed further (items 2 to 4, 6 and 7):

- `README.md`
- `dialog_darwin.go`
- `webview_darwin.go`
- `webview_darwin_test.go`
- `webview_linux.go`
- `webview_windows.go`

Added for mullion (items 3 to 6):

- `doc.go`
- `filedialog.go`, `filedialog_darwin.go`, `filedialog_linux.go`,
  `filedialog_windows.go`, `filedialog_unsupported.go`
- `question.go`, `question_darwin.go`, `question_linux.go`,
  `question_windows.go`, `question_unsupported.go`, `question_test.go`
- `pump_linux.go`, `pump_other.go`
- `webview_unsupported.go`

Changed further since the merge (item 8):

- `download_test.go`, `ephemeral_test.go`, `find_test.go`, `helpers_test.go`,
  `hideuntilloaded_test.go`, `history_test.go`, `localpage_test.go`,
  `mediacapture_test.go`, `mediaorigin_test.go`, `navigation_test.go`,
  `newwindow_test.go`, `nobridge_test.go`, `nsappfirst_darwin_test.go`,
  `onclose_linux_test.go`, `scheme.go`, `schemereuse_test.go`,
  `scriptdialog_test.go`, `urlchange_test.go`,
  `webview2_scheme_windows_test.go`, `webview2_windows.go`, `webview_common.go`,
  `webview_darwin.go`, `webview_darwin_test.go`, `webview_linux.go`,
  `webview_linux_test.go`, `webview_windows.go`, `webview_windows_test.go`,
  `zoom_test.go`

Added for mullion since the merge (item 8):

- `slowreport_test.go`, `testdata/localpage-outside.css`,
  `testdeadline_test.go`, `windowstyle.go`, `windowstyle_darwin_test.go`
