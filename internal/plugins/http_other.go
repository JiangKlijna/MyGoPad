//go:build !windows

package plugins

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// httpGetOncePlatform fetches the URL with the system curl. curl follows
// redirects itself, so no Location is returned.
func httpGetOncePlatform(u parsedHTTPURL, raw string) (HTTPResult, string, error) {
	marker := "\n__MYGOPAD_STATUS__"
	cmd := exec.Command("curl",
		"-sS", "-L",
		"--max-time", strconv.Itoa(httpTimeout),
		"--max-filesize", strconv.Itoa(httpMaxBody),
		"-w", marker+"%{http_code}",
		raw,
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	out := stdout.String()
	i := strings.LastIndex(out, marker)
	if i < 0 {
		if runErr != nil {
			if msg := strings.TrimSpace(stderr.String()); msg != "" {
				return HTTPResult{}, "", fmt.Errorf("%s", msg)
			}
			return HTTPResult{}, "", runErr
		}
		return HTTPResult{}, "", fmt.Errorf("curl returned no HTTP status")
	}
	status, err := strconv.Atoi(strings.TrimSpace(out[i+len(marker):]))
	if err != nil || status == 0 {
		if runErr != nil {
			if msg := strings.TrimSpace(stderr.String()); msg != "" {
				return HTTPResult{}, "", fmt.Errorf("%s", msg)
			}
			return HTTPResult{}, "", runErr
		}
		return HTTPResult{}, "", fmt.Errorf("invalid HTTP status from curl")
	}
	body := out[:i]
	if len(body) > httpMaxBody {
		body = body[:httpMaxBody]
	}
	return HTTPResult{Status: status, Body: body}, "", nil
}
