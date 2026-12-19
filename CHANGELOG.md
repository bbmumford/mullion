# Changelog

## [0.2.0](https://github.com/bbmumford/mullion/compare/v0.1.0...v0.2.0) (2026-12-19)


### Features

* a Go-drawn window can start hidden and be shown and hidden from the tray, and WebView windows take the window options and can be moved ([dd635e9](https://github.com/bbmumford/mullion/commit/dd635e932459841a00f8777819f6c17208b8aeb9))
* the widgets package draws a gauge and a line, area or bar chart, rasterised at the window's pixel density ([d4a313a](https://github.com/bbmumford/mullion/commit/d4a313a9c372b2c2115e69dc93e32e816fb446c5))
* tray menu items take an icon size and a coloured, bold or italic label, and a tray can show a title beside its icon ([6b793dd](https://github.com/bbmumford/mullion/commit/6b793dd76e135d89b6b81fdd20318959780dee98))

## 0.1.0 (2026-12-07)


### ⚠ BREAKING CHANGES

* ScrollBarsAttrs, ScrollBarsExt, DefaultAccent, DefaultBackground and Typicon are removed from native/widgets; the mobilerun -name flag is removed; a macOS bundle config's "arch" field is no longer read.

### Bug Fixes

* a Wayland text-input done event whose serial is not the current commit count applies its committed text but does not show its preedit ([a45f510](https://github.com/bbmumford/mullion/commit/a45f5107774264cafc63225f1671bb099752dfeb))
* go vet passes: C addresses are read through cPointer and GL offsets are passed as integers ([99b5742](https://github.com/bbmumford/mullion/commit/99b5742c1823608d9bd4d6b5fa053393403547fa))
* golang.org/x/image is raised to v0.45.0, whose VP8L decoder no longer allocates without bound ([d72d171](https://github.com/bbmumford/mullion/commit/d72d17188d3886e73214fd6810e56973647218ee))
* golangci-lint's errcheck, staticcheck and ineffassign findings are fixed ([dd4e6d4](https://github.com/bbmumford/mullion/commit/dd4e6d44bd615cee07ba8e2f7257cd8da279f418))
* the bundler drops its path cache after its own writes and deletes, so a finished, failed or deleted build shows at once ([46d05d5](https://github.com/bbmumford/mullion/commit/46d05d5de7b9f2a0b45b53be751b069e8104c920))
* the bundler's installer identity picker says it is loading and stays closed until the identities have loaded, like the other identity pickers ([862f5a1](https://github.com/bbmumford/mullion/commit/862f5a11fbb14dfad4a81fc92f5fef93e2073c48))
* the bundler's Mac App Store provisioning profile menu says it is loading and stays closed until the profiles have loaded, and then names a pinned profile ([7014c1b](https://github.com/bbmumford/mullion/commit/7014c1bec16a1362daf9213c1ab30a387330850e))
* the bundler's signing identity pickers say they are loading, and stay closed, until the identities have loaded ([8acf070](https://github.com/bbmumford/mullion/commit/8acf070c311bbc1f5b83f7d0f4535614905513d4))
* the bundler's startup load publishes each signing list with its ready flag under the frame lock, and requests a frame after each ([e17bec1](https://github.com/bbmumford/mullion/commit/e17bec1e6535b6e8d28600a77065832691a760f7))
* the linux audio backend restarts a stream whose device stopped taking samples, as the other backends do ([c0cc7f5](https://github.com/bbmumford/mullion/commit/c0cc7f59e0d2070048db35bd1b295fbba2bafe50))


### Code Refactoring

* forms kept only for older callers and configs are removed ([55e02f8](https://github.com/bbmumford/mullion/commit/55e02f852da70ea0bccc220f2b276ebe1cbb6d3e))
