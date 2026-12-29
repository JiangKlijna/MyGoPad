package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// instanceMessage is one command line handed from a later launch to the
// running instance through a small file in the config directory's inbox.
type instanceMessage struct {
	Args       []string `json:"args"`
	WorkingDir string   `json:"workingDir"`
}

func instanceInboxDir(configDir string) string {
	return filepath.Join(configDir, "launch-inbox")
}

// queueInstanceLaunch writes the command line of a second launch for the
// first instance to pick up. Each message is written to a temporary file and
// renamed atomically so the reader never sees a partial JSON document.
func queueInstanceLaunch(configDir string, args []string, workingDir string) error {
	dir := instanceInboxDir(configDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(instanceMessage{Args: args, WorkingDir: workingDir})
	if err != nil {
		return err
	}
	name := fmt.Sprintf("%d-%d.json", time.Now().UnixNano(), os.Getpid())
	tmp := filepath.Join(dir, "."+name+".tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, filepath.Join(dir, name)); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// readQueuedLaunches consumes all pending launch messages in name order.
func readQueuedLaunches(configDir string) []instanceMessage {
	dir := instanceInboxDir(configDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []instanceMessage
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		_ = os.Remove(path)
		var msg instanceMessage
		if err := json.Unmarshal(data, &msg); err == nil {
			out = append(out, msg)
		}
	}
	return out
}

// applyQueuedLaunches handles messages already waiting when startup finishes.
func (a *App) applyQueuedLaunches() {
	for _, msg := range readQueuedLaunches(a.configDir) {
		a.handleSecondInstance(msg.Args, msg.WorkingDir)
	}
}

// watchLaunchQueue polls the inbox on a background goroutine and applies
// forwarded command lines on the main thread through uiDo.
func (a *App) watchLaunchQueue() {
	stop := make(chan struct{})
	a.launchQueueStop = stop
	go func() {
		ticker := time.NewTicker(150 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				msgs := readQueuedLaunches(a.configDir)
				if len(msgs) == 0 {
					continue
				}
				a.uiDo(func() {
					for _, msg := range msgs {
						a.handleSecondInstance(msg.Args, msg.WorkingDir)
					}
				})
			}
		}
	}()
}
