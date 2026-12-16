package convert

import (
	"slices"
	"testing"
)

func TestExecutableDialogFilters(t *testing.T) {
	cases := []struct {
		name string
		goos string
		exe  string
		want []dialogFilter
	}{
		{
			name: "windows with exe",
			goos: "windows",
			exe:  "ffmpeg",
			want: []dialogFilter{
				{displayName: "目标可执行文件 (ffmpeg)", pattern: "ffmpeg.exe;ffmpeg.cmd;ffmpeg.bat"},
				{displayName: "可执行文件", pattern: "*.exe"},
				{displayName: "所有文件", pattern: "*.*"},
			},
		},
		{
			name: "windows trims exe",
			goos: "windows",
			exe:  "  um_cli_rs  ",
			want: []dialogFilter{
				{displayName: "目标可执行文件 (um_cli_rs)", pattern: "um_cli_rs.exe;um_cli_rs.cmd;um_cli_rs.bat"},
				{displayName: "可执行文件", pattern: "*.exe"},
				{displayName: "所有文件", pattern: "*.*"},
			},
		},
		{
			name: "windows without exe",
			goos: "windows",
			exe:  "",
			want: []dialogFilter{
				{displayName: "可执行文件", pattern: "*.exe"},
				{displayName: "所有文件", pattern: "*.*"},
			},
		},
		{
			name: "windows whitespace exe",
			goos: "windows",
			exe:  "   ",
			want: []dialogFilter{
				{displayName: "可执行文件", pattern: "*.exe"},
				{displayName: "所有文件", pattern: "*.*"},
			},
		},
		{
			name: "darwin with exe returns no filters",
			goos: "darwin",
			exe:  "ffmpeg",
			want: nil,
		},
		{
			name: "darwin without exe returns no filters",
			goos: "darwin",
			exe:  "",
			want: nil,
		},
		{
			name: "linux with exe",
			goos: "linux",
			exe:  "ffmpeg",
			want: []dialogFilter{
				{displayName: "目标可执行文件 (ffmpeg)", pattern: "ffmpeg"},
				{displayName: "所有文件", pattern: "*"},
			},
		},
		{
			name: "linux trims exe",
			goos: "linux",
			exe:  " adb ",
			want: []dialogFilter{
				{displayName: "目标可执行文件 (adb)", pattern: "adb"},
				{displayName: "所有文件", pattern: "*"},
			},
		},
		{
			name: "linux without exe",
			goos: "linux",
			exe:  "",
			want: []dialogFilter{
				{displayName: "所有文件", pattern: "*"},
			},
		},
		{
			name: "linux whitespace exe",
			goos: "linux",
			exe:  "\t ",
			want: []dialogFilter{
				{displayName: "所有文件", pattern: "*"},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := executableDialogFilters(tc.goos, tc.exe)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("executableDialogFilters(%q, %q) = %#v, want %#v", tc.goos, tc.exe, got, tc.want)
			}
		})
	}
}
