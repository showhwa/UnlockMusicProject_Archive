//go:build darwin && !ios && !server

package app

import (
	"strings"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func configureAboutMenu(app *application.App, version string) {
	menu := application.DefaultApplicationMenu()
	// Wails' Help menu contains only "Learn More", which navigates the main window to wails.io.
	menu.RemoveMenuItem(menu.FindByRole(application.HelpMenu))
	// Clear the role so Wails dispatches the click instead of using AppKit's default selector.
	menu.FindByRole(application.About).SetRole(application.NoRole).OnClick(func(_ *application.Context) {
		application.InvokeSync(func() {
			nsApp := objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
			nsApp.Send(objc.RegisterName("orderFrontStandardAboutPanelWithOptions:"), aboutOptions(version))
		})
	})
	app.Menu.Set(menu)
}

func aboutOptions(version string) objc.ID {
	nsString := func(s string) objc.ID {
		return objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), s)
	}
	options := objc.ID(objc.GetClass("NSMutableDictionary")).Send(objc.RegisterName("dictionary"))
	set := objc.RegisterName("setObject:forKey:")
	options.Send(set, nsString(strings.TrimPrefix(version, "v")), nsString("ApplicationVersion"))
	// An absent Version falls back to CFBundleVersion. An empty one hides it.
	options.Send(set, nsString(""), nsString("Version"))
	return options
}
