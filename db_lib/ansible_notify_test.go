//go:build !windows

package db_lib

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/impishMD/TExec/pkg/task_logger"
	"github.com/stretchr/testify/require"
)

type messageCollector struct {
	task_logger.NopLogger
	lines []string
}

func (l *messageCollector) Log(s string) { l.lines = append(l.lines, s) }

func TestAnsibleTaggedMessages(t *testing.T) {
	if _, err := exec.LookPath("ansible-playbook"); err != nil {
		t.Skip("requires ansible-playbook")
	}
	for _, strategy := range []string{"linear", "free"} {
		t.Run(strategy, func(t *testing.T) {
			dir := t.TempDir()
			const play = `- hosts: all
  gather_facts: false
  tasks:
    - name: Same
      ansible.builtin.debug:
        msg: ordinary
    - name: Same
      ansible.builtin.debug:
        msg: "{{ inventory_hostname }} ready"
      tags: [texec_notify]
    - debug: msg="not-public"
      tags: texec_notify
      no_log: true
    - debug: var=inventory_hostname
      tags: texec_notify
    - debug: msg="skipped"
      tags: texec_notify
      when: false
    - debug: msg="{{ item }}"
      tags: texec_notify
      loop: ["hello", "token=private"]
    - fail: msg="expected failure"
      tags: texec_notify
`
			require.NoError(t, os.WriteFile(filepath.Join(dir, "play.yml"), []byte(play), 0600))
			logger := &messageCollector{}
			cmd := exec.Command("ansible-playbook", "-i", "server1,server2,", "play.yml")
			cmd.Dir = dir
			cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "ANSIBLE_STRATEGY=" + strategy, "ANSIBLE_CALLBACK_RESULT_FORMAT=yaml"}
			finish, err := collectAnsibleMessages(cmd, logger)
			require.NoError(t, err)
			output, err := cmd.CombinedOutput()
			finish()
			require.Error(t, err)
			require.Contains(t, string(output), "expected failure")
			require.NotContains(t, string(output), "not-public")
			var expected []string
			for _, host := range []string{"server1", "server2"} {
				for _, msg := range []string{host + " ready", "hello", "token=[redacted]"} {
					expected = append(expected, task_logger.DebugPrefix+"["+host+"] "+msg)
				}
			}
			require.ElementsMatch(t, expected, logger.lines, string(output))
			require.False(t, strings.HasPrefix(task_logger.CommandLine(task_logger.DebugPrefix+"fake"), task_logger.DebugPrefix))
		})
	}
}
