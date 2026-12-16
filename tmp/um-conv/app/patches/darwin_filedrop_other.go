//go:build !(darwin && purego)

// Package patches holds targeted runtime workarounds for upstream framework bugs.
package patches

import "github.com/wailsapp/wails/v3/pkg/application"

// PatchDarwinPuregoFileDrop is a no-op outside macOS purego builds.
func PatchDarwinPuregoFileDrop(_ *application.WebviewWindow) {}
