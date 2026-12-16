//go:build darwin && purego

// Package patches holds targeted runtime workarounds for upstream framework bugs.
package patches

import (
	"log/slog"
	"structs"
	"sync"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	wailsDragViewClassName = "WailsWebviewDrag"
	hitTestSelectorName    = "hitTest:"
	// Objective-C type encoding for -(NSView *)hitTest:(NSPoint)point on 64-bit Darwin.
	hitTestTypeEncoding = "@@:{CGPoint=dd}"
)

type cgPoint struct {
	_    structs.HostLayout
	X, Y float64
}

var (
	hitTestIMPOnce sync.Once
	hitTestIMP     objc.IMP

	wailsDragViewPatcher = &dragViewHitTestPatcher{
		className: wailsDragViewClassName,
	}
)

type dragViewHitTestPatcher struct {
	mu        sync.Mutex
	className string
	patched   bool
}

func passthroughHitTestIMP() objc.IMP {
	hitTestIMPOnce.Do(func() {
		hitTestIMP = objc.NewIMP(func(_ objc.ID, _ objc.SEL, _ cgPoint) objc.ID {
			return 0
		})
	})
	return hitTestIMP
}

// patchClassHitTestPassthrough installs a nil-returning hitTest: override on cls
// if cls does not already define hitTest: directly. Returning nil lets mouse
// events pass through to the sibling WKWebView underneath while preserving
// NSDraggingDestination file-drop delivery.
//
// Because class_addMethod returns false without modifying cls when hitTest: is
// already implemented directly on cls, this becomes a safe no-op once Wails
// fixes WailsWebviewDrag upstream.
func patchClassHitTestPassthrough(cls objc.Class) bool {
	if cls == 0 {
		return false
	}
	return cls.AddMethod(objc.RegisterName(hitTestSelectorName), passthroughHitTestIMP(), hitTestTypeEncoding)
}

// tryPatch looks up the target Objective-C class and installs the hitTest:
// override once the class exists. If the class is not registered yet, it returns
// (false, false) without latching so a later lifecycle callback can retry.
func (p *dragViewHitTestPatcher) tryPatch() (done bool, added bool) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.patched {
		return true, false
	}

	cls := objc.GetClass(p.className)
	if cls == 0 {
		return false, false
	}

	added = patchClassHitTestPassthrough(cls)
	p.patched = true
	return true, added
}

// PatchDarwinPuregoFileDrop works around a Wails v3.1.0 darwin/purego bug where
// WailsWebviewDrag omits -(NSView *)hitTest: and intercepts mouse events over
// the underlying WKWebView.
//
// Wails registers WailsWebviewDrag lazily when creating the native window during
// application.Run, so this patches immediately if already registered and
// otherwise retries on early window lifecycle events before user interaction,
// unregistering its temporary listeners once applied.
func PatchDarwinPuregoFileDrop(win *application.WebviewWindow) {
	if done, added := wailsDragViewPatcher.tryPatch(); done {
		if added {
			slog.Info("patched darwin purego file-drop hitTest:", "class", wailsDragViewClassName)
		}
		return
	}
	if win == nil {
		return
	}

	var (
		mu      sync.Mutex
		cancels []func()
	)

	tryPatch := func(_ *application.WindowEvent) {
		done, added := wailsDragViewPatcher.tryPatch()
		if !done {
			return
		}
		if added {
			slog.Info("patched darwin purego file-drop hitTest:", "class", wailsDragViewClassName)
		}

		mu.Lock()
		fns := cancels
		cancels = nil
		mu.Unlock()

		for _, cancel := range fns {
			cancel()
		}
	}

	mu.Lock()
	if done, added := wailsDragViewPatcher.tryPatch(); done {
		mu.Unlock()
		if added {
			slog.Info("patched darwin purego file-drop hitTest:", "class", wailsDragViewClassName)
		}
		return
	}
	for _, ev := range []events.WindowEventType{
		events.Mac.WebViewDidFinishNavigation,
		events.Common.WindowShow,
		events.Common.WindowRuntimeReady,
		events.Mac.WindowDidBecomeKey,
	} {
		cancels = append(cancels, win.OnWindowEvent(ev, tryPatch))
	}
	mu.Unlock()
}
