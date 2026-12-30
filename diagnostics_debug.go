//go:build !production

package main

// debugBuild is true for development builds (wails3 dev, go run, go test).
// Release builds use -tags production and hide the diagnostics UI unless
// PenguinSpace is started with --diagnostics.
const debugBuild = true
