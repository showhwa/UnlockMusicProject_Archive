//go:build darwin && purego

package patches

import (
	"runtime"
	"structs"
	"sync"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type cgSize struct {
	_             structs.HostLayout
	Width, Height float64
}

type cgRect struct {
	_      structs.HostLayout
	Origin cgPoint
	Size   cgSize
}

var (
	loadAppKitOnce sync.Once
	loadAppKitErr  error
)

func requireAppKit(t *testing.T) objc.Class {
	t.Helper()
	loadAppKitOnce.Do(func() {
		_, loadAppKitErr = purego.Dlopen(
			"/System/Library/Frameworks/AppKit.framework/AppKit",
			purego.RTLD_NOW|purego.RTLD_GLOBAL,
		)
	})
	if loadAppKitErr != nil {
		t.Fatalf("failed to load AppKit: %v", loadAppKitErr)
	}
	nsView := objc.GetClass("NSView")
	if nsView == 0 {
		t.Fatal("NSView class not found after loading AppKit")
	}
	return nsView
}

func withAutoreleasePool(fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	poolCls := objc.GetClass("NSAutoreleasePool")
	pool := objc.ID(poolCls).Send(objc.RegisterName("alloc")).Send(objc.RegisterName("init"))
	defer pool.Send(objc.RegisterName("drain"))

	fn()
}

func newView(cls objc.Class, frame cgRect) objc.ID {
	return objc.ID(cls).
		Send(objc.RegisterName("alloc")).
		Send(objc.RegisterName("initWithFrame:"), frame)
}

func TestPatchClassHitTestPassthrough(t *testing.T) {
	nsViewCls := requireAppKit(t)

	overlayCls, err := objc.RegisterClass(
		"UmConvTestOverlayWithoutHitTest",
		nsViewCls,
		nil,
		nil,
		nil,
	)
	if err != nil {
		t.Fatalf("RegisterClass failed: %v", err)
	}

	withAutoreleasePool(func() {
		frame := cgRect{Size: cgSize{Width: 200, Height: 200}}
		point := cgPoint{X: 50, Y: 50}
		addSubviewSel := objc.RegisterName("addSubview:")
		hitTestSel := objc.RegisterName(hitTestSelectorName)
		releaseSel := objc.RegisterName("release")

		contentView := newView(nsViewCls, frame)
		defer contentView.Send(releaseSel)

		bottomView := newView(nsViewCls, frame)
		contentView.Send(addSubviewSel, bottomView)
		bottomView.Send(releaseSel)

		overlayView := newView(overlayCls, frame)
		contentView.Send(addSubviewSel, overlayView)
		overlayView.Send(releaseSel)

		if got := contentView.Send(hitTestSel, point); got != overlayView {
			t.Fatalf("before patch: contentView.hitTest = %#x, want overlayView %#x", got, overlayView)
		}

		if !patchClassHitTestPassthrough(overlayCls) {
			t.Fatal("patchClassHitTestPassthrough returned false, want true on first patch")
		}

		if got := overlayView.Send(hitTestSel, point); got != 0 {
			t.Fatalf("after patch: overlayView.hitTest = %#x, want 0 (nil)", got)
		}

		if got := contentView.Send(hitTestSel, point); got != bottomView {
			t.Fatalf("after patch: contentView.hitTest = %#x, want bottomView %#x", got, bottomView)
		}

		if patchClassHitTestPassthrough(overlayCls) {
			t.Fatal("patchClassHitTestPassthrough returned true on second call, want false (idempotent)")
		}
	})
}

func TestPatchClassHitTestPreservesExistingImplementation(t *testing.T) {
	nsViewCls := requireAppKit(t)
	hitTestSel := objc.RegisterName(hitTestSelectorName)

	var customCalled bool
	customCls, err := objc.RegisterClass(
		"UmConvTestOverlayWithHitTest",
		nsViewCls,
		nil,
		nil,
		[]objc.MethodDef{
			{
				Cmd: hitTestSel,
				Fn: func(self objc.ID, _ objc.SEL, _ cgPoint) objc.ID {
					customCalled = true
					return self
				},
			},
		},
	)
	if err != nil {
		t.Fatalf("RegisterClass failed: %v", err)
	}

	if patchClassHitTestPassthrough(customCls) {
		t.Fatal("patchClassHitTestPassthrough overwrote existing hitTest: implementation")
	}

	withAutoreleasePool(func() {
		frame := cgRect{Size: cgSize{Width: 200, Height: 200}}
		view := newView(customCls, frame)
		defer view.Send(objc.RegisterName("release"))

		got := view.Send(hitTestSel, cgPoint{X: 10, Y: 10})
		if !customCalled {
			t.Fatal("existing hitTest: implementation was not called")
		}
		if got != view {
			t.Fatalf("existing hitTest: returned %#x, want self %#x", got, view)
		}
	})
}

func TestPatchClassHitTestZeroClass(t *testing.T) {
	if patchClassHitTestPassthrough(0) {
		t.Fatal("patchClassHitTestPassthrough(0) = true, want false")
	}
}

func TestDragViewHitTestPatcherDoesNotLatchBeforeClassExists(t *testing.T) {
	nsViewCls := requireAppKit(t)

	const className = "UmConvTestLateDragView"
	patcher := &dragViewHitTestPatcher{className: className}

	if done, added := patcher.tryPatch(); done || added {
		t.Fatalf("before class registration: tryPatch() = (%v, %v), want (false, false)", done, added)
	}
	if patcher.patched {
		t.Fatal("patcher latched before class was registered")
	}

	lateCls, err := objc.RegisterClass(className, nsViewCls, nil, nil, nil)
	if err != nil {
		t.Fatalf("RegisterClass failed: %v", err)
	}

	if done, added := patcher.tryPatch(); !done || !added {
		t.Fatalf("after class registration: tryPatch() = (%v, %v), want (true, true)", done, added)
	}
	if !patcher.patched {
		t.Fatal("patcher did not mark patched after applying hitTest:")
	}

	if done, added := patcher.tryPatch(); !done || added {
		t.Fatalf("second tryPatch() = (%v, %v), want (true, false)", done, added)
	}

	withAutoreleasePool(func() {
		view := newView(lateCls, cgRect{Size: cgSize{Width: 100, Height: 100}})
		defer view.Send(objc.RegisterName("release"))

		if got := view.Send(objc.RegisterName(hitTestSelectorName), cgPoint{X: 25, Y: 25}); got != 0 {
			t.Fatalf("patched late view hitTest = %#x, want 0 (nil)", got)
		}
	})

	// Nil window should be a safe no-op and must not latch when WailsWebviewDrag is absent.
	PatchDarwinPuregoFileDrop(nil)
	if objc.GetClass(wailsDragViewClassName) == 0 && wailsDragViewPatcher.patched {
		t.Fatal("PatchDarwinPuregoFileDrop(nil) latched before WailsWebviewDrag was registered")
	}
}
