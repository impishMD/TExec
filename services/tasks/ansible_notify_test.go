package tasks

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/impishMD/TExec/db"
	"github.com/impishMD/TExec/pkg/task_logger"
	"github.com/impishMD/TExec/pkg/taskmessage"
	"github.com/stretchr/testify/require"
)

func TestTaggedOutputAndAlerts(t *testing.T) {
	f := newTaskRunnerRunFixture(t)
	defer f.store.Close()
	f.pool.logger = make(chan logRecord, 120)
	f.pool.workflowRepo = f.store
	r := &TaskRunner{Task: f.task, Template: f.template, pool: &f.pool}
	r.Template.App = db.AppAnsible
	p, id := r.Task.ProjectID, r.Task.ID
	r.Log(task_logger.DebugPrefix + "[web] v1.0")
	for i := 0; i < 105; i++ {
		r.Log("ordinary")
	}
	r.Log("ERROR: not ready")
	r.Log(task_logger.DebugPrefix + "[db] v1.1\nERROR: tagged")
	var logs []logRecord
	for len(f.pool.logger) > 0 {
		logs = append(logs, <-f.pool.logger)
	}
	f.pool.writeLogs(logs)
	items, err := f.store.GetProjectTasks(p, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, 2, items[0].DebugCount)
	count, err := f.store.GetTaskDebugCount(p, id)
	require.NoError(t, err)
	require.Equal(t, 2, count)
	rows, err := f.store.GetTaskOutputs(p, id, db.RetrieveQueryParams{DebugOnly: true})
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.True(t, rows[0].Debug)
	require.Equal(t, "[web] v1.0", rows[0].Output)
	_, err = f.store.GetTaskDebugSummary(p+1, id)
	require.Error(t, err)
	settings := taskmessage.Defaults("en")
	settings.Success = "OK\n{{ task.debug }}"
	settings.Error = "{{ task.error }}\n{{task.debug}}"
	channel, err := f.store.GetAlertChannel(p, "telegram")
	require.NoError(t, err)
	raw, err := json.Marshal(settings)
	require.NoError(t, err)
	channel.MessageTemplates = new(string(raw))
	require.NoError(t, f.store.SetAlertChannel(channel))
	r.Task.Status = task_logger.TaskSuccessStatus
	require.Equal(t, "OK\n[web] v1.0\n[db] v1.1\nERROR: tagged", r.projectAlertMessage("telegram"))
	r.Task.Status = task_logger.TaskFailStatus
	require.Equal(t, "ERROR: not ready\n[web] v1.0\n[db] v1.1\nERROR: tagged", r.projectAlertMessage("telegram"))
	for i := 0; i < 20; i++ {
		_, err = f.store.CreateTaskOutput(db.TaskOutput{TaskID: id, Time: time.Now(), Debug: true, Output: "additional"})
		require.NoError(t, err)
	}
	require.Contains(t, r.projectAlertMessage("telegram"), "…")
}
