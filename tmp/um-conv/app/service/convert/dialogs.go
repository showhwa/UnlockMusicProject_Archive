package convert

import (
	"errors"
	"fmt"
	"runtime"
	"strings"

	"git.um-react.app/um/um-conv/app/utils/fileopen"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// dialogCancelMessage is the Windows file-dialog dismissal from Wails
// (cfd.ErrorCancelled). That sentinel lives in an internal package, so match
// the message. Cancelling a picker is an empty selection, not a failure.
const dialogCancelMessage = "cancelled by user"

func dialogCancelled(err error) bool {
	for err != nil {
		if err.Error() == dialogCancelMessage {
			return true
		}
		err = errors.Unwrap(err)
	}
	return false
}

func pickDirectory(title string) (string, error) {
	dir, err := application.Get().Dialog.OpenFile().
		SetTitle(title).
		CanChooseFiles(false).
		CanChooseDirectories(true).
		PromptForSingleSelection()
	if dialogCancelled(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(dir), nil
}

// SelectDirectory 选择输出目录。取消时返回空字符串。
func (s *ConvertService) SelectDirectory() (string, error) {
	return pickDirectory("选择输出目录")
}

type dialogFilter struct {
	displayName string
	pattern     string
}

func executableDialogFilters(goos, exe string) []dialogFilter {
	exe = strings.TrimSpace(exe)
	switch goos {
	case "windows":
		var filters []dialogFilter
		if exe != "" {
			filters = append(filters, dialogFilter{
				displayName: fmt.Sprintf("目标可执行文件 (%s)", exe),
				pattern:     fmt.Sprintf("%s.exe;%s.cmd;%s.bat", exe, exe, exe),
			})
		}
		return append(filters,
			dialogFilter{displayName: "可执行文件", pattern: "*.exe"},
			dialogFilter{displayName: "所有文件", pattern: "*.*"},
		)
	case "darwin":
		// On macOS, calling AddFilter attaches Wails's NSOpenPanelDelegate,
		// which treats every pattern as a literal file extension and disables
		// extensionless executables (e.g. ffmpeg, um_cli_rs, adb).
		return nil
	default:
		var filters []dialogFilter
		if exe != "" {
			filters = append(filters, dialogFilter{
				displayName: fmt.Sprintf("目标可执行文件 (%s)", exe),
				pattern:     exe,
			})
		}
		return append(filters, dialogFilter{displayName: "所有文件", pattern: "*"})
	}
}

// SelectExecutable 选择可执行文件。取消时返回空字符串。
func (s *ConvertService) SelectExecutable(title string, exe string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		title = "选择可执行文件"
	}
	dialog := application.Get().Dialog.OpenFile().
		SetTitle(title).
		SetButtonText("选择").
		TreatsFilePackagesAsDirectories(true).
		ShowHiddenFiles(true).
		CanChooseFiles(true).
		CanChooseDirectories(false)
	for _, filter := range executableDialogFilters(runtime.GOOS, exe) {
		dialog = dialog.AddFilter(filter.displayName, filter.pattern)
	}
	path, err := dialog.PromptForSingleSelection()
	if dialogCancelled(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(path), nil
}

// PlayFile 用系统默认程序打开文件（播放音视频）。
func (s *ConvertService) PlayFile(path string) error {
	return fileopen.Open(path)
}

// OpenContainingFolder 在文件管理器中打开所在目录并选中该文件。
func (s *ConvertService) OpenContainingFolder(path string) error {
	return fileopen.Reveal(path)
}
