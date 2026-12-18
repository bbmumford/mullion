# Altered source: go-shirei

This directory is an altered version of **go-shirei**. It is not the original
software.

- Project: <https://github.com/hasenj/go-shirei>, module `go.hasen.dev/shirei`
- Merged: commit `26d6369dce19fc82643f4f403d2dd87907f85437` (v0.9.1, 2026-11-16)
- Copyright (c) 2026 Judi Systems, under the zlib licence, whose text is
  [`COPYING`](COPYING) beside this file and
  [`../licenses/LICENSE.shirei`](../licenses/LICENSE.shirei)

go-shirei's authors did not write the alterations described here and are not
responsible for them. go-shirei's three build tools are altered in the same
way and live in [`../cmd`](../cmd/ALTERED.md).

## How it was altered

1. **Module and package.** Import paths moved from `go.hasen.dev/shirei` to
   `github.com/bbmumford/mullion/native`, the root package clause became
   `package native`, and every qualified reference moved with it. The nested
   modules `ext/camera`, `ext/darkmode` and `ext/window` are part of this module,
   without their own `go.mod` and `go.sum`. gofmt then re-sorted the import
   blocks and realigned the lines the rewrite touched.
2. **The project's name.** Every other occurrence of the upstream name was
   replaced with `mullion`: identifiers, the C functions and Objective-C classes
   that cross the cgo boundary, environment variable names, the capability file
   (`ext/camera/mullion.capabilities`), the root file `mullion.go`, and the
   prose of comments and documents.
3. **Addresses handed to native code are pinned.** `gpurender/d3d11_windows.go`,
   `gpurender/gles.go` and `gpurender/metal_macos.go` hold Go memory with
   `runtime.Pinner` while Direct3D 11, OpenGL ES or Metal has its address, where
   the original passed a bare `uintptr`.
4. **Shared Objective-C helpers.** `cocoabackend/cocoa_appkit_darwin.go` takes its
   selector cache from `../internal/objc`, which the WebView and tray code use
   too.
5. **Added for mullion.** Package documentation (`doc.go`, `widgets/doc.go`) and
   new widgets, each in a file of its own: a value-bound `Select`, `Card`,
   `Form`, `Accordion`, `Tree`, `DateField`, `Calendar`, `Markdown` and
   `TextGrid`.
6. **Not carried.** `demos/`, `promos/`, `examples/`, `behavior_test/`,
   `layout_tests/`, the `shirei_tester` and `behavior_runner` tools, `README.md`,
   `CHANGELOG.md`, the images under `docs/` and at the top level, and the
   `go.mod` and `go.sum` files. go-shirei's `COPYING` is carried unchanged,
   beside this file and as
   [`../licenses/LICENSE.shirei`](../licenses/LICENSE.shirei).
7. **Corrections to the carried prose.** Comments and documents that say who
   wrote, vendored or changed something name go-shirei
   (`internal/wayland/README.md`, `internal/wayland/cursorshape/cursorshape.go`,
   and go-shirei's issue numbers in `waylandbackend/`). Module paths written in
   documents and comments are this tree's (`github.com/bbmumford/mullion/native/...`,
   and `github.com/bbmumford/mullion/cmd/...` for the tools), and where prose
   names go-shirei's root package, as in `native.Vec4`, it uses this tree's
   package name. `docs/migration-v0.8.0.md` opens by saying it is go-shirei's
   note for its own v0.8.0 release.

8. **Changed in mullion since the merge.** go vet's unsafeptr check passes:
   addresses that C, Objective-C and GL hand back are read through `cPointer`
   (one copy for Metal and GL in `gpurender/cpointer.go`), GL attribute offsets
   and the GBM device handle are passed as integers, and `noescape` reads its
   pointer back through the uintptr's address (`noescape_test.go` holds the
   attribute builders at no allocation). Tests no longer depend on the machine:
   the cache and input tests hold the frame lock, snapshots compare only where
   default and Japanese text resolve to the faces their goldens were drawn with
   (`snap.go`), the text ring's cost test compares two ring sizes and bounds
   each append's latency (wider in race builds: `widgets/race_test.go`,
   `widgets/norace_test.go`), and the colour-paint test follows the installed
   emoji font's tables. Forms kept only for older callers are removed:
   `widgets.ScrollBarsAttrs`, `ScrollBarsExt`, `DefaultAccent`,
   `DefaultBackground` and `Typicon`; `docs/appearance-tutorial.md` no longer
   names the presets. golangci-lint's findings are fixed: unchecked errors are
   handled or discarded explicitly, the widgets and backends name the root
   package (`native.`) instead of dot-importing it, and staticcheck's and
   ineffassign's points are taken, in the vendored `internal/wayland` too. Code
   nothing used is removed where other code does its work: the trace flag
   (`drive/trace.go`; the trace paths read `traceDir` under `traceMu`), the
   package-level glyph cache copies (`glyphcache.go`; the cache lives on
   `Resources`), the GL flip-Y probe (`gpurender/gles_api.go`; the shader flips
   with `destFlip`), the log view's row index field, the cocoa window pointer
   helper and the Metal blit encoder's selectors. Code used only on some
   platforms builds only there: the camera's pending capture and its errors for
   ios and android (both backends finish through `finishPending`), the EGL
   window-surface bindings with the android bindings, the browser key handlers
   in `jsbackend/jsbackend_js.go`, and the vendored xkbcommon handle types for
   linux; the Wayland text-input disable sequence has one copy
   (`disableTextInput`), and the AudioQueue layout fields nothing reads are
   blank. A Wayland text-input done event whose serial is not the current commit
   count applies its committed text but does not show its preedit
   (`waylandbackend/waylandime_linux.go`). The linux audio backend restarts a
   stream whose device stopped taking samples, through the watchdog the other
   backends run (`app/audio_linux.go`). The software renderer's snapshot tests
   accept one level of difference per channel, which its antialiased corners
   show between amd64 and arm64 (`compareImageWithin` in `snap.go`,
   `snap_test.go`); `CompareImage` stays exact. `widgets/gauge.go` and
   `widgets/chart.go` add a gauge and a line, area or bar chart, rasterised in
   Go at the window's pixel density by `widgets/figure.go` (which keeps each
   image under a key made from what it shows) and shown as images. The main
   window can start hidden (`app.SetupHidden` in `app/hidden_desktop.go` and
   `app/hidden_stub.go`, and each desktop backend's `SetupHidden`) and
   `ext/window.Hide` takes it off screen again (`HideMain` in the cocoa, win32,
   Wayland and X11 backends), `Activate` showing it; the X11 backend gains
   `Activate`, which maps and raises the window.

### Reading the text in this directory

Item 2 reached prose as well as code, so most comments and documents that
go-shirei's authors wrote now say "mullion" where they said "shirei". Where
they describe the library (its frame model, its backends, its tools, its log
tag and file names), that library is now this tree, mullion's Go-drawn
surface, and the name is right. Where a statement is about who wrote, designed
or changed something, it was go-shirei's authors, unless the file is listed
below as added for mullion; item 7 corrected the statements that said
otherwise outright.

## The files

Each file compared with its counterpart at the merged commit, after items 1
and 2 are applied to the upstream text:

| directory | files | unchanged | items 1–2 only | changed further | added for mullion |
|---|---:|---:|---:|---:|---:|
| (top level) | 88 | 0 | 60 | 24 | 4 |
| `androidbackend/` | 9 | 3 | 6 | 0 | 0 |
| `app/` | 39 | 11 | 19 | 6 | 3 |
| `audio/` | 6 | 3 | 0 | 3 | 0 |
| `cocoabackend/` | 9 | 0 | 5 | 4 | 0 |
| `docs/` | 20 | 0 | 18 | 2 | 0 |
| `drive/` | 4 | 0 | 3 | 1 | 0 |
| `editorfile/` | 2 | 0 | 1 | 1 | 0 |
| `ext/` | 35 | 9 | 17 | 9 | 0 |
| `gpurender/` | 26 | 6 | 9 | 10 | 1 |
| `internal/` | 54 | 27 | 10 | 17 | 0 |
| `iosbackend/` | 4 | 0 | 4 | 0 | 0 |
| `ioshost/` | 1 | 0 | 1 | 0 | 0 |
| `jsbackend/` | 9 | 1 | 5 | 3 | 0 |
| `testdata/` | 18 | 18 | 0 | 0 | 0 |
| `tools/` | 1 | 0 | 0 | 1 | 0 |
| `waylandbackend/` | 34 | 0 | 19 | 15 | 0 |
| `widgets/` | 108 | 17 | 4 | 62 | 25 |
| `win32backend/` | 17 | 4 | 11 | 2 | 0 |
| `x11backend/` | 20 | 5 | 10 | 5 | 0 |
| **total** | **504** | **104** | **202** | **165** | **33** |

The counts leave out this file and `COPYING`.

Changed further:

- `cocoabackend/cocoa_appkit_darwin.go` (item 4)
- `gpurender/d3d11_windows.go`, `gpurender/gles.go`, `gpurender/metal_macos.go`
  (item 3)
- `docs/migration-v0.8.0.md`, `internal/wayland/README.md`,
  `internal/wayland/cursorshape/cursorshape.go` (item 7)

Added for mullion (item 5):

- `doc.go`
- `widgets/doc.go`
- `widgets/accordion.go`
- `widgets/calendar.go`, `widgets/calendar_test.go`
- `widgets/card.go`
- `widgets/datefield.go`, `widgets/datefield_test.go`
- `widgets/form.go`, `widgets/form_test.go`
- `widgets/markdown.go`, `widgets/markdown_inline.go`,
  `widgets/markdown_parse.go`, `widgets/markdown_test.go`
- `widgets/select.go`, `widgets/select_test.go`
- `widgets/textgrid.go`, `widgets/textgrid_test.go`
- `widgets/tree.go`, `widgets/tree_test.go`

Changed further since the merge (item 8):

- `attrs.go`, `fonts.go`, `glyphcache.go`, `glyphcache_color_test.go`,
  `hashing.go`, `im_os_test.go`, `images.go`, `images_registry_test.go`,
  `inputcmd.go`, `inputcmd_test.go`, `inputprofile.go`, `inputprofile_test.go`,
  `layout_diagnostics_test.go`, `mullion.go`, `noescape.go`, `perf.go`,
  `regioncache.go`, `renderpng.go`, `scaledimage.go`, `shadow.go`, `snap.go`,
  `softrender_test.go`, `text.go`, `vars.go`
- `app/app_darwin.go`, `app/app_linux.go`, `app/app_windows.go`, `app/audio.go`,
  `app/audio_darwin.go`, `app/audio_linux.go`
- `audio/audio_test.go`, `audio/stream_test.go`, `audio/wav.go`
- `cocoabackend/cocoa_appkit_darwin.go`, `cocoabackend/cocoa_darwin.go`,
  `cocoabackend/context_darwin.go`, `cocoabackend/example/main.go`
- `docs/appearance-tutorial.md`
- `drive/trace.go`
- `editorfile/file.go`
- `ext/camera/camera_android.go`, `ext/camera/camera_ios.go`,
  `ext/camera/camera_pending.go`, `ext/camera/errors.go`,
  `ext/window/window.go`, `ext/window/window_activate_linux.go`,
  `ext/window/window_activate_stub.go`, `ext/window/window_darwin.go`,
  `ext/window/window_windows.go`
- `gpurender/gles.go`, `gpurender/gles_android.go`, `gpurender/gles_api.go`,
  `gpurender/gles_api_android.go`, `gpurender/gles_api_linux.go`,
  `gpurender/gles_linux.go`, `gpurender/metal_darwin_test.go`,
  `gpurender/metal_macos.go`, `gpurender/metal_objc_darwin.go`
- `internal/atspi/bridge.go`, `internal/atspi/bridge_test.go`,
  `internal/dragtrace/dragtrace.go`, `internal/iconimg/iconimg.go`,
  `internal/wayland/dmabuf/dmabuf.go`, `internal/wayland/wl/context.go`,
  `internal/wayland/wl/context_roundtrip_test.go`,
  `internal/wayland/wl/context_timeout_test.go`, `internal/wayland/wl/event.go`,
  `internal/wayland/wlclient/wlclient.go`,
  `internal/wayland/wlcursor/wlcursor.go`,
  `internal/wayland/wlcursor/xcursor/parser_test.go`,
  `internal/wayland/wlcursor/xcursor/xcursor.go`,
  `internal/wayland/xkbcommon/functions_purego_linux.go`,
  `internal/wayland/xkbcommon/purego_types.go`
- `jsbackend/input.go`, `jsbackend/jsbackend_decor_js.go`,
  `jsbackend/jsbackend_js.go`
- `tools/readme_screenshots/main.go`
- `waylandbackend/background_linux.go`,
  `waylandbackend/clipboard_linux_test.go`, `waylandbackend/placement_linux.go`,
  `waylandbackend/popup_linux.go`, `waylandbackend/waylandbackend_linux.go`,
  `waylandbackend/waylandclipboard_linux.go`,
  `waylandbackend/waylandcursor_linux.go`,
  `waylandbackend/waylanddecor_linux.go`, `waylandbackend/waylandgpu_linux.go`,
  `waylandbackend/waylandicon_linux.go`, `waylandbackend/waylandime_linux.go`,
  `waylandbackend/waylandime_linux_test.go`,
  `waylandbackend/waylandkeyboard_linux.go`,
  `waylandbackend/window_controls_linux_test.go`,
  `waylandbackend/window_routing_linux_test.go`
- `widgets/access_stamp_test.go`, `widgets/accessibility_test.go`,
  `widgets/bench_test.go`, `widgets/busy.go`, `widgets/button.go`,
  `widgets/checks.go`, `widgets/checks_test.go`, `widgets/comfort.go`,
  `widgets/directoryinput.go`, `widgets/directoryinput_test.go`,
  `widgets/drag_drop.go`, `widgets/drive_click_test.go`,
  `widgets/editdecode.go`, `widgets/editdecode_test.go`,
  `widgets/filebrowser.go`, `widgets/fileselector.go`, `widgets/focus.go`,
  `widgets/focus_visible_test.go`, `widgets/fpscounter.go`,
  `widgets/fuzzypath.go`, `widgets/imagewipe.go`, `widgets/keyboard_test.go`,
  `widgets/linesel.go`, `widgets/logview.go`, `widgets/logview_pin_test.go`,
  `widgets/menu.go`, `widgets/menu_scroll_test.go`, `widgets/microns.go`,
  `widgets/openurl.go`, `widgets/pixelorder_test.go`,
  `widgets/profilebutton.go`, `widgets/progress.go`, `widgets/reveal_test.go`,
  `widgets/scroll.go`, `widgets/scroll_pin_repro_test.go`,
  `widgets/scroll_restore_test.go`, `widgets/scroll_shrink_test.go`,
  `widgets/scroll_to_end_test.go`, `widgets/scroll_wheel_bottom_test.go`,
  `widgets/segmented.go`, `widgets/segmented_test.go`,
  `widgets/semantic_test.go`, `widgets/slider.go`, `widgets/snapshot_test.go`,
  `widgets/table.go`, `widgets/table_scroll_test.go`, `widgets/tabs.go`,
  `widgets/texteditor.go`, `widgets/texteditor_test.go`, `widgets/textinput.go`,
  `widgets/textinput_focus_test.go`, `widgets/textinput_motion_preview_test.go`,
  `widgets/textinput_test.go`, `widgets/textlayout.go`,
  `widgets/textlayout_test.go`, `widgets/textring_test.go`, `widgets/theme.go`,
  `widgets/theme_controls.go`, `widgets/theme_dark.go`, `widgets/toast.go`,
  `widgets/typicons.go`, `widgets/vlist_visible_test.go`
- `win32backend/win32backend_windows.go`, `win32backend/window_state_windows.go`
- `x11backend/popup.go`, `x11backend/x11backend.go`, `x11backend/x11icon.go`,
  `x11backend/x11ime_linux.go`, `x11backend/x11shm.go`

Added for mullion since the merge (item 8):

- `app/audio_linux_test.go`, `app/hidden_desktop.go`, `app/hidden_stub.go`,
  `gpurender/cpointer.go`, `noescape_test.go`, `snap_test.go`, `vars_test.go`,
  `widgets/chart.go`, `widgets/figure.go`, `widgets/figure_test.go`,
  `widgets/gauge.go`, `widgets/norace_test.go`, `widgets/race_test.go`

Third-party parts inside this tree that go-shirei itself carried (the Android
native-app glue, the Wayland bindings, three fonts) keep their own licences;
[`../NOTICE`](../NOTICE) lists them.
