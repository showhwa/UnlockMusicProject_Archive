package protocol

// ProbeRequest asks the backend whether an external executable is usable.
type ProbeRequest struct {
	Exe  string `json:"exe"`
	Path string `json:"path"` // empty = auto-detect via PATH
}

// ProbeResult is the unified probe response. Extra fields (e.g. encoders) are omitted when unused.
type ProbeResult struct {
	OK       bool     `json:"ok"`
	Error    string   `json:"error,omitempty"`
	Version  string   `json:"version,omitempty"`
	Path     string   `json:"path,omitempty"`
	Encoders []string `json:"encoders,omitempty"` // ffmpeg-only
}

// ToolSearchDir is one directory (outside PATH) where external tools are looked up.
type ToolSearchDir struct {
	Path   string `json:"path"`
	Exists bool   `json:"exists"` // an existing directory; the UI disables "browse" otherwise
}

// ToolSearchDirs lists where external tools are looked up: Extra first (in order), then Path.
type ToolSearchDirs struct {
	Extra []ToolSearchDir `json:"extra"`
	Path  []string        `json:"path"` // PATH split into directories
}
