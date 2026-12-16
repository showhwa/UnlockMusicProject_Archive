package settings

import (
	"fmt"
	"os"
	"path/filepath"

	"git.um-react.app/um/um-conv/app/logger"
	"git.um-react.app/um/um-conv/app/probe"
	"git.um-react.app/um/um-conv/app/protocol"
	"git.um-react.app/um/um-conv/app/settingstore"
	"git.um-react.app/um/um-conv/app/utils/fileopen"
)

// SettingsService is the Wails façade over settingstore.Store.
type SettingsService struct {
	store      *settingstore.Store
	openFile   func(string) error
	logPath    func() (string, error)
	syncLogger func() error
	searchDirs func() probe.SearchDirs
	statPath   func(string) (os.FileInfo, error)
}

// NewSettingsService wraps an existing settings store for Wails.
func NewSettingsService(s *settingstore.Store) *SettingsService {
	return &SettingsService{
		store:      s,
		openFile:   fileopen.Open,
		logPath:    logger.Path,
		syncLogger: logger.Sync,
		searchDirs: probe.CurrentSearchDirs,
		statPath:   os.Stat,
	}
}

// GetSettings 读取当前设置（Wails）
func (s *SettingsService) GetSettings() protocol.SettingsState {
	return s.store.SnapshotState()
}

// GetOutputProfiles 返回可选输出格式列表
func (s *SettingsService) GetOutputProfiles() []protocol.OutputProfile {
	return s.store.Profiles()
}

// SaveSettings 整包校验后落盘并通知变更
func (s *SettingsService) SaveSettings(next protocol.Settings) error {
	return s.store.Save(next)
}

// PatchSettings 用 RFC 7396 JSON Merge Patch 合并局部更新，校验后落盘并通知变更
func (s *SettingsService) PatchSettings(patch map[string]any) (protocol.SettingsState, error) {
	return s.store.PatchState(patch)
}

// ProbeExecutable 检测外部可执行文件是否可用，返回版本与能力信息（业务失败写在结果里，不返回 error）。
func (s *SettingsService) ProbeExecutable(req protocol.ProbeRequest) protocol.ProbeResult {
	return probe.Probe(req)
}

// OpenLogFile 刷新日志缓冲并使用系统默认程序打开日志文件。
func (s *SettingsService) OpenLogFile() error {
	if s.syncLogger != nil {
		_ = s.syncLogger()
	}
	path, err := s.logPath()
	if err != nil {
		return fmt.Errorf("获取日志文件路径失败: %w", err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("日志文件不存在: %s", path)
		}
		return fmt.Errorf("无法访问日志文件: %w", err)
	}
	if fi.IsDir() {
		return fmt.Errorf("日志路径是目录: %s", path)
	}
	if err := s.openFile(path); err != nil {
		return fmt.Errorf("无法打开日志文件: %w", err)
	}
	return nil
}

// OpenConfigFile 确保配置文件存在并使用系统默认程序打开它。
func (s *SettingsService) OpenConfigFile() error {
	path, err := s.store.EnsureConfigFile()
	if err != nil {
		return fmt.Errorf("准备配置文件失败: %w", err)
	}
	if err := s.openFile(path); err != nil {
		return fmt.Errorf("无法打开配置文件: %w", err)
	}
	return nil
}

// GetToolSearchDirs 返回外部工具的查找目录：PATH 以外的目录（按查找顺序，附带是否存在）与 PATH 目录列表。
func (s *SettingsService) GetToolSearchDirs() protocol.ToolSearchDirs {
	dirs := s.searchDirs()
	result := protocol.ToolSearchDirs{
		Extra: make([]protocol.ToolSearchDir, 0, len(dirs.Extra)),
		Path:  append([]string{}, dirs.Path...),
	}
	for _, dir := range dirs.Extra {
		result.Extra = append(result.Extra, protocol.ToolSearchDir{Path: dir, Exists: s.dirExists(dir)})
	}
	return result
}

// OpenToolSearchDir 在系统文件管理器中打开外部工具的查找目录；只允许打开当前查找列表（PATH 以外）里的目录。
func (s *SettingsService) OpenToolSearchDir(dir string) error {
	allowed := false
	for _, candidate := range s.searchDirs().Extra {
		if dir != "" && filepath.Clean(candidate) == filepath.Clean(dir) {
			allowed = true
			break
		}
	}
	if !allowed {
		return fmt.Errorf("不是外部工具的查找目录: %s", dir)
	}
	if !s.dirExists(dir) {
		return fmt.Errorf("目录不存在: %s", dir)
	}
	if err := s.openFile(dir); err != nil {
		return fmt.Errorf("无法打开目录: %w", err)
	}
	return nil
}

func (s *SettingsService) dirExists(dir string) bool {
	info, err := s.statPath(dir)
	return err == nil && info.IsDir()
}
