//go:build darwin && !ios && !server

package app

import (
	"runtime"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func TestAboutOptions(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		t.Fatal(err)
	}
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))
	options := aboutOptions("v1.2.3-alpha-2-gabcdef-dirty")
	for key, want := range map[string]string{"ApplicationVersion": "1.2.3-alpha-2-gabcdef-dirty", "Version": ""} {
		name := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), key)
		value := options.Send(objc.RegisterName("objectForKey:"), name)
		if value == 0 || objc.Send[string](value, objc.RegisterName("UTF8String")) != want {
			t.Errorf("expected %s to be explicitly set to %q", key, want)
		}
	}
}
