// Package iconstage stages the project's PNG and Icon Composer assets into build/.
package iconstage

import (
	"fmt"
	"os"
	"path/filepath"
)

const iconJSON = `{
  "fill" : {
    "automatic-gradient" : "srgb:0.47451,0.40392,0.89804,1.00000"
  },
  "groups" : [
    {
      "layers" : [
        {
          "image-name" : "icon.svg",
          "name" : "icon",
          "position" : {
            "scale" : 1.0,
            "translation-in-points" : [
              0.0,
              0.0
            ]
          }
        }
      ],
      "shadow" : {
        "kind" : "neutral",
        "opacity" : 0.5
      },
      "specular" : true,
      "translucency" : {
        "enabled" : true,
        "value" : 0.5
      }
    }
  ],
  "supported-platforms" : {
    "circles" : [
      "watchOS"
    ],
    "squares" : "shared"
  }
}
`

// Stage copies app/assets/icon.png to build/appicon.png and stages
// app/assets/icon.svg into build/appicon.icon under root.
func Stage(root string) error {
	pngData, err := os.ReadFile(filepath.Join(root, "app", "assets", "icon.png"))
	if err != nil {
		return fmt.Errorf("read icon.png: %w", err)
	}
	svgData, err := os.ReadFile(filepath.Join(root, "app", "assets", "icon.svg"))
	if err != nil {
		return fmt.Errorf("read icon.svg: %w", err)
	}

	buildDir := filepath.Join(root, "build")
	if err := os.MkdirAll(buildDir, 0o755); err != nil {
		return fmt.Errorf("mkdir build: %w", err)
	}

	if err := os.WriteFile(filepath.Join(buildDir, "appicon.png"), pngData, 0o644); err != nil {
		return fmt.Errorf("write appicon.png: %w", err)
	}

	iconBundle := filepath.Join(buildDir, "appicon.icon")
	if err := os.RemoveAll(iconBundle); err != nil {
		return fmt.Errorf("remove old appicon.icon: %w", err)
	}

	assetsDir := filepath.Join(iconBundle, "Assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return fmt.Errorf("mkdir appicon.icon/Assets: %w", err)
	}

	if err := os.WriteFile(filepath.Join(assetsDir, "icon.svg"), svgData, 0o644); err != nil {
		return fmt.Errorf("write appicon.icon/Assets/icon.svg: %w", err)
	}

	if err := os.WriteFile(filepath.Join(iconBundle, "icon.json"), []byte(iconJSON), 0o644); err != nil {
		return fmt.Errorf("write appicon.icon/icon.json: %w", err)
	}

	return nil
}
