# Changelog

## 0.1.0 (2026-12-04)


### ⚠ BREAKING CHANGES

* ScrollBarsAttrs, ScrollBarsExt, DefaultAccent, DefaultBackground and Typicon are removed from native/widgets; the mobilerun -name flag is removed; a macOS bundle config's "arch" field is no longer read.

### Bug Fixes

* go vet passes: C addresses are read through cPointer and GL offsets are passed as integers ([99b5742](https://github.com/bbmumford/mullion/commit/99b5742c1823608d9bd4d6b5fa053393403547fa))
* golang.org/x/image is raised to v0.45.0, whose VP8L decoder no longer allocates without bound ([d72d171](https://github.com/bbmumford/mullion/commit/d72d17188d3886e73214fd6810e56973647218ee))
* golangci-lint's errcheck, staticcheck and ineffassign findings are fixed ([dd4e6d4](https://github.com/bbmumford/mullion/commit/dd4e6d44bd615cee07ba8e2f7257cd8da279f418))


### Code Refactoring

* forms kept only for older callers and configs are removed ([55e02f8](https://github.com/bbmumford/mullion/commit/55e02f852da70ea0bccc220f2b276ebe1cbb6d3e))
