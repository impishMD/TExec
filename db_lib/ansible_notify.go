package db_lib

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/impishMD/TExec/pkg/notificationmessage"
	"github.com/impishMD/TExec/pkg/task_logger"
)

//go:embed ansible/texec_notify.py
var notifyStrategy []byte

// Resolve paths with Ansible itself so repository, home and system config
// retain their precedence. Never log the dump: unrelated options can be secret.
func strategyPaths(cmd *exec.Cmd) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	config := exec.CommandContext(ctx, filepath.Join(filepath.Dir(cmd.Path), "ansible-config"), "dump", "--format", "json")
	config.Dir, config.Env, config.SysProcAttr = cmd.Dir, cmd.Env, cmd.SysProcAttr
	config.WaitDelay = 250 * time.Millisecond
	data, err := config.Output()
	if err != nil {
		return nil, err
	}
	var options []struct {
		Name  string
		Value json.RawMessage
	}
	if err = json.Unmarshal(data, &options); err != nil {
		return nil, err
	}
	for _, option := range options {
		if option.Name == "DEFAULT_STRATEGY_PLUGIN_PATH" {
			var paths []string
			err = json.Unmarshal(option.Value, &paths)
			return paths, err
		}
	}
	return nil, os.ErrNotExist
}

// A private pipe keeps tagged results separate from untrusted command output.
// Only the Ansible controller writes to it. Do not select or force a strategy.
func collectAnsibleMessages(cmd *exec.Cmd, logger task_logger.Logger) (func(), error) {
	if runtime.GOOS == "windows" || len(cmd.ExtraFiles) != 0 {
		return func() {}, nil
	}
	paths, err := strategyPaths(cmd)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "texec-notify-")
	if err != nil {
		return nil, err
	}
	for _, name := range []string{"linear.py", "free.py"} {
		if err = os.WriteFile(filepath.Join(dir, name), notifyStrategy, 0600); err != nil {
			os.RemoveAll(dir)
			return nil, err
		}
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	cmd.Env = append(cmd.Env, "ANSIBLE_STRATEGY_PLUGINS="+strings.Join(append(paths, dir), string(os.PathListSeparator)))
	cmd.ExtraFiles = []*os.File{writer}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer reader.Close()
		scan := bufio.NewScanner(reader)
		for scan.Scan() {
			var fields []string
			if json.Unmarshal(scan.Bytes(), &fields) != nil || len(fields) != 2 {
				continue
			}
			if text := notificationmessage.DebugText(fields[0], fields[1]); text != "" {
				logger.Log(task_logger.DebugPrefix + text)
			}
		}
	}()
	return func() {
		_ = writer.Close()
		// Descendants can outlive the controller and inherit the descriptor.
		_ = reader.SetReadDeadline(time.Now().Add(time.Second))
		<-done
		os.RemoveAll(dir)
	}, nil
}
