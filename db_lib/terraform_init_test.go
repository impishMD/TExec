package db_lib

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/impishMD/TExec/db"
	"github.com/impishMD/TExec/pkg/task_logger"
	"github.com/impishMD/TExec/util"
	"github.com/stretchr/testify/require"
)

type initPromptLogger struct {
	task_logger.NopLogger
	listener task_logger.StatusListener
	answer   task_logger.TaskStatus
}

func (l *initPromptLogger) AddStatusListener(listener task_logger.StatusListener) {
	l.listener = listener
}

func (l *initPromptLogger) AddLogListener(listener task_logger.LogListener) {
	listener(time.Now(), "Do you want to copy existing state to the new backend?")
}

func (l *initPromptLogger) SetStatus(status task_logger.TaskStatus) {
	l.listener(status)
	if status == task_logger.TaskWaitingConfirmation {
		l.listener(l.answer)
	}
}

func TestTerraformInit(t *testing.T) {
	for _, tc := range []struct {
		name, command string
		answer        task_logger.TaskStatus
		fails         bool
	}{
		{"silent success", "exit 0", "", false},
		{"silent failure", "exit 1", "", true},
		{"confirm", "read answer && test \"$answer\" = yes", task_logger.TaskConfirmed, false},
		{"reject", "read answer && test \"$answer\" = no", task_logger.TaskRejected, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			app := TerraformApp{}
			if tc.answer == "" {
				app.SetLogger(task_logger.NopLogger{})
			} else {
				app.SetLogger(&initPromptLogger{answer: tc.answer})
			}
			err := app.runInit(exec.CommandContext(ctx, "sh", "-c", tc.command))
			require.NoError(t, ctx.Err())
			require.Equal(t, tc.fails, err != nil, "%v", err)
		})
	}
}

func TestTerragruntForwardsOnlyTerraformArguments(t *testing.T) {
	require.Equal(t, []string{"run", "--tf-path=terraform", "--", "workspace", "list"},
		terragruntArgs(nil, []string{"workspace", "list"}))
	require.Equal(t, []string{"run", "--tf-path", "tofu", "--", "plan", "-lock=false"},
		terragruntArgs([]string{"--tf-path", "tofu"}, []string{"plan", "-lock=false"}))
	require.Equal(t, []string{"run", "--tf-path=tofu", "--", "init"},
		terragruntArgs(nil, []string{"init", "--tf-path=tofu"}))
}

func TestTerraformApplyArgsDoNotDiscardDefaultPlanArgs(t *testing.T) {
	old := util.Config
	util.Config = &util.ConfigType{TmpPath: t.TempDir(), Process: &util.ConfigProcess{}}
	t.Cleanup(func() { util.Config = old })
	dir := t.TempDir()
	path := filepath.Join(dir, "terraform")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\necho \"$@\" >> args\n"), 0700))
	app := TerraformApp{Name: path, Repository: db.Repository{GitURL: dir}}
	app.SetLogger(task_logger.NopLogger{})
	require.NoError(t, app.Run(LocalAppRunningArgs{
		CliArgs:        map[string][]string{"default": {"-refresh=false"}, "apply": {"-compact-warnings"}},
		TaskParams:     &db.TerraformTaskParams{},
		TemplateParams: &db.TerraformTemplateParams{AutoApprove: true},
	}))
	data, err := os.ReadFile(filepath.Join(dir, "args"))
	require.NoError(t, err)
	require.Equal(t, "plan -refresh=false\napply -auto-approve -compact-warnings\n", string(data))
}
