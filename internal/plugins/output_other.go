//go:build !windows

package plugins

// decodeCommandOutput leaves command output as-is on Unix platforms, where
// command output is expected to be UTF-8.
func decodeCommandOutput(data []byte) string {
	return string(data)
}
