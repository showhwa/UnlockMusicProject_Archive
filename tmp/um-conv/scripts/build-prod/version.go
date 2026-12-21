package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"git.um-react.app/um/um-conv/scripts/internal/product"
)

// git describe may return just a commit hash when no tag is reachable.
func numericVersion(version string) string {
	core, _, _ := strings.Cut(strings.TrimPrefix(version, "v"), "-")
	core, _, _ = strings.Cut(core, "+")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return "0.0.0"
	}
	for i, part := range parts {
		n, err := strconv.ParseUint(part, 10, 16)
		if err != nil {
			return "0.0.0"
		}
		parts[i] = strconv.Itoa(int(n))
	}
	return strings.Join(parts, ".")
}

func writeWindowsInfo(src, dst, version string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	var info struct {
		Fixed map[string]string            `json:"fixed"`
		Info  map[string]map[string]string `json:"info"`
	}
	if err := json.Unmarshal(data, &info); err != nil {
		return err
	}
	if info.Fixed == nil || len(info.Info) == 0 {
		return fmt.Errorf("missing version resources in %s", src)
	}
	fixed := numericVersion(version) + ".0"
	info.Fixed["file_version"], info.Fixed["product_version"] = fixed, fixed
	for _, locale := range info.Info {
		// Existing build/ scaffolds are reused. Upgrade only the old defaults
		// so metadata supplied via a custom build.toml survives packaging.
		for _, field := range []struct{ key, old, value string }{
			{"ProductName", "音视频转换器", product.Name},
			{"CompanyName", "um-conv", product.Company},
			{"FileDescription", "音视频转换器最小示例", product.Description},
			{"LegalCopyright", "(c) 2026", product.Copyright},
			{"Comments", "Wails v3 + React + ffmpeg", product.URL},
		} {
			if locale[field.key] == "" || locale[field.key] == field.old {
				locale[field.key] = field.value
			}
		}
		display := strings.TrimPrefix(version, "v")
		locale["FileVersion"], locale["ProductVersion"] = display, display
	}
	data, err = json.Marshal(info)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}

var manifestVersion = regexp.MustCompile(`(<assemblyIdentity\b[^>]*\bversion=")[^"]*(")`)
var bundleVersion = regexp.MustCompile(`(<key>CFBundleVersion</key>\s*<string>)[^<]*(<)`)
var shortVersion = regexp.MustCompile(`(<key>CFBundleShortVersionString</key>\s*<string>)[^<]*(<)`)

var bundleCopyright = regexp.MustCompile(`(<key>NSHumanReadableCopyright</key>\s*<string>)[^<]*(<)`)

type xmlField struct {
	pattern *regexp.Regexp
	value   string
}

func writeResourceXML(src, dst string, fields ...xmlField) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	for _, field := range fields {
		if !field.pattern.Match(data) {
			return fmt.Errorf("missing version field %s in %s", field.pattern, src)
		}
		data = field.pattern.ReplaceAll(data, []byte("${1}"+field.value+"${2}"))
	}
	return os.WriteFile(dst, data, 0644)
}
