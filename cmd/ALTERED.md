# Altered source: go-shirei's build tools

`mullion-web`, `mullion-mobilerun` and `mullion-bundle` are altered versions of
go-shirei's `cmd/shirei_web`, `cmd/shirei_mobilerun` and `cmd/shirei_bundle`.
They are not the original software.

- Project: <https://github.com/hasenj/go-shirei>, module `go.hasen.dev/shirei`
- Merged: commit `26d6369dce19fc82643f4f403d2dd87907f85437` (v0.9.1, 2026-11-16)
- Copyright (c) 2026 Judi Systems, under the zlib licence, whose text is
  [`COPYING`](COPYING) beside this file and
  [`../licenses/LICENSE.shirei`](../licenses/LICENSE.shirei)

go-shirei's authors did not write the alterations described here and are not
responsible for them. The library these tools build for is
[`../native`](../native/ALTERED.md).

## How they were altered

1. **Module and directories.** Imports were rewritten as in
   `../native/ALTERED.md` item 1, and each tool's directory was renamed
   (`shirei_web` to `mullion-web`, `shirei_mobilerun` to `mullion-mobilerun`,
   `shirei_bundle` to `mullion-bundle`).
2. **The name in one place.** The project name, its title, the environment
   variable prefix, the reverse-DNS prefix of application ids, the Android glue
   package and class, the logcat tag, the capability file name, log prefixes and
   temporary directory patterns come from `../internal/brand` (written for
   mullion) instead of being spelled out where they are used.
3. **The Android glue class** is `dev.mullion.host.MullionActivity`
   (`embed/MullionActivity.java` in `mullion-bundle` and `mullion-mobilerun`),
   and the JNI symbols in `../native/androidbackend/jni.c` are named to match.
   The Xcode scheme of `mullion-mobilerun`'s embedded iOS host is
   `mullion.xcscheme`.
4. **Main packages are found with `go list`.** `packages.go` in `mullion-bundle`
   and `mullion-mobilerun` asks the toolchain for the module's main packages
   where the original text-searched the tree for `func main`, which also removed
   the `go.hasen.dev/textsearch` dependency.
5. **Module paths in the text** of the READMEs and of
   `mullion-mobilerun/embed/ios-run.sh` (a comment and its usage text) are this
   tree's.
6. **Not carried.** `shirei_tester` and `behavior_runner`, which run go-shirei's
   behaviour programs; those programs were not carried either.

The note on reading the text in `../native/ALTERED.md` applies here as well:
where the tools' comments and READMEs say "mullion", they describe what the
tools are now; who wrote them is go-shirei's authors.

7. **Changed in mullion since the merge.** Forms kept for older configs and
   callers are removed: the single-architecture `arch` field of a macOS config
   and the architecture and output a config without them was given (validation
   refuses such a config), `versionOKForRelease`, and mullion-mobilerun's
   `MullionPkg`, `MainPkg.ImportPath` and `-name`. golangci-lint's findings are
   fixed: unchecked errors are handled or discarded explicitly, the tools name
   the widgets package instead of dot-importing it, and error strings start in
   lower case. Code nothing used is removed where other code does its work: the
   bundler's per-platform checks without the working-directory identity checks,
   its readiness booleans, the old screen aliases and the full-screen progress
   screen, the old edit entry, the per-version card and its reveal label, the
   progress reset and single-step success, the global job list and the
   last-build lookup; mobilerun's relative icon path and runtime shortening. The
   bundler's signing identity pickers say they are loading, and stay closed,
   until the background load of identities ends (`identityChoices` in
   `mullion-bundle/identity_picker.go`). The bundler drops its path cache after
   its own writes and deletes (a finished or failed job, a deleted build), so
   its views show the change at once. The bundler's signing lists, the startup
   load that fills them and the identity pickers are moved out of
   `mullion-bundle/gui.go` into `mullion-bundle/identity_picker.go`, which is
   therefore go-shirei's code altered although no upstream file has its name.
   The startup load publishes each signing list together with its ready flag
   under the frame lock, and requests a frame after each, so a frame never reads
   a list while the load writes it. The installer identity picker is the shared
   picker over the installer identities: it says it is loading and stays closed
   until the load ends, offers only Mac App Store installer identities, and says
   none were found only after the load; each identity picker carries an access
   name. The Mac App Store provisioning profile menu reads the profiles the same
   load publishes: it says it is loading (or shows a pinned file's name) and
   stays closed until the load ends, says none were found only after it, and
   names a pinned profile from the loaded list (`provisionProfilePicker` in
   `mullion-bundle/identity_picker.go`). The rest of `mullion-bundle/gui.go` is
   moved, declaration by declaration and unchanged, into one file per screen and
   per kind of job (`gui_main_list.go`, `gui_edit.go`, `gui_packaging.go`,
   `gui_app.go`, `gui_history.go`, `gui_jobs.go`, `gui_bundle_apple.go`,
   `gui_bundle_other.go`); `gui.go` keeps the state, the screen snapshots,
   `guiMain`, `RootView`, the header and the field label. Those files are
   go-shirei's code altered although no upstream file has their names.

## The files

Each file compared with its counterpart at the merged commit, after item 1 and
the name replacement are applied to the upstream text:

| directory | files | unchanged | rewrite only | changed further | added for mullion |
|---|---:|---:|---:|---:|---:|
| `mullion-bundle/` | 40 | 6 | 4 | 28 | 2 |
| `mullion-mobilerun/` | 25 | 5 | 8 | 12 | 0 |
| `mullion-web/` | 7 | 2 | 2 | 3 | 0 |
| **total** | **72** | **13** | **14** | **43** | **2** |

The counts leave out this file and `COPYING`.

Changed further (items 2 to 5):

- `mullion-bundle/`: `android.go`, `android_adb.go`, `config.go`, `desktop.go`,
  `gui.go`, `ios.go`, `macos.go`, `main.go`, `packages.go`, `provision.go`
- `mullion-mobilerun/`: `android_build.go`, `android_embed.go`,
  `capabilities.go`, `config.go`, `config_test.go`, `embed/ios-run.sh`,
  `gui.go`, `ios_embed.go`, `ios_run.go`, `ios_sims.go`, `main.go`,
  `packages.go`
- `mullion-web/`: `compiler.go`, `gallery.go`, `main.go`

Changed further since the merge (item 7):

- `mullion-bundle/android.go`, `mullion-bundle/config.go`,
  `mullion-bundle/desktop.go`, `mullion-bundle/desktop_test.go`,
  `mullion-bundle/gui.go`, `mullion-bundle/gui_app.go`,
  `mullion-bundle/gui_bundle_apple.go`, `mullion-bundle/gui_bundle_other.go`,
  `mullion-bundle/gui_edit.go`, `mullion-bundle/gui_history.go`,
  `mullion-bundle/gui_jobs.go`, `mullion-bundle/gui_main_list.go`,
  `mullion-bundle/gui_packaging.go`, `mullion-bundle/identity_picker.go`,
  `mullion-bundle/ios.go`, `mullion-bundle/macos.go`,
  `mullion-bundle/pathcache.go`, `mullion-bundle/progress.go`,
  `mullion-bundle/provision.go`, `mullion-bundle/releases.go`,
  `mullion-bundle/releases_test.go`, `mullion-bundle/resources.go`,
  `mullion-bundle/reveal.go`, `mullion-bundle/version.go`,
  `mullion-bundle/version_test.go`
- `mullion-mobilerun/android_build.go`, `mullion-mobilerun/capabilities.go`,
  `mullion-mobilerun/config.go`, `mullion-mobilerun/gui.go`,
  `mullion-mobilerun/ios_embed.go`, `mullion-mobilerun/ios_sims.go`,
  `mullion-mobilerun/main.go`, `mullion-mobilerun/packages.go`
- `mullion-web/compiler.go`, `mullion-web/main.go`

Added for mullion since the merge (item 7):

- `mullion-bundle/identity_test.go`, `mullion-bundle/pathcache_test.go`

`mullion-web/wasm_exec.js` is the Go Authors' file, unchanged, under the BSD
licence in [`../licenses/LICENSE.golang`](../licenses/LICENSE.golang).
