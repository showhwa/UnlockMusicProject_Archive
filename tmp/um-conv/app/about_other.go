//go:build !darwin || ios || server

package app

import "github.com/wailsapp/wails/v3/pkg/application"

func configureAboutMenu(_ *application.App, _ string) {}
