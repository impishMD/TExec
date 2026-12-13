package db_lib

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/impishMD/TExec/db"
	"github.com/impishMD/TExec/pkg/task_logger"
	"github.com/impishMD/TExec/util"
)

type TerraformApp struct {
	Logger           task_logger.Logger
	Template         db.Template
	Repository       db.Repository
	Inventory        db.Inventory
	statusMu         sync.RWMutex
	status           task_logger.TaskStatus
	Name             string // Name is the name of the terraform binary
	PlanHasNoChanges bool   // PlanHasNoChanges is true if terraform plan has no changes
	backendFilename  string // backendFilename is the name of the backend file
}

func (t *TerraformApp) getStatus() task_logger.TaskStatus {
	t.statusMu.RLock()
	defer t.statusMu.RUnlock()
	return t.status
}

// Terragrunt 1.x requires explicit forwarding for commands such as workspace.
// Preserve the configured engine and keep wrapper flags out of Terraform.
func terragruntArgs(wrapper, args []string) []string {
	out := []string{"run"}
	var forwarded []string
	hasPath := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--tf-path" || strings.HasPrefix(a, "--tf-path=") {
			hasPath = true
			out = append(out, a)
			if a == "--tf-path" && i+1 < len(args) {
				i++
				out = append(out, args[i])
			}
			continue
		}
		forwarded = append(forwarded, a)
	}
	for _, a := range wrapper {
		if a == "--tf-path" || strings.HasPrefix(a, "--tf-path=") {
			hasPath = true
		}
	}
	out = append(out, wrapper...)
	if !hasPath {
		out = append(out, "--tf-path=terraform")
	}
	return append(append(out, "--"), forwarded...)
}

func (t *TerraformApp) makeCmd(command string, args []string, environmentVars []string) *exec.Cmd {

	app := util.Config.Apps[t.Name]
	if app.AppPath != "" {
		command = app.AppPath
	}
	if t.Name == string(db.AppTerragrunt) {
		args = terragruntArgs(app.AppArgs, args)
	} else {
		args = append(append([]string{}, app.AppArgs...), args...)
	}

	cmd := exec.Command(command, args...) //nolint:gosec
	cmd.Dir = t.GetFullPath()

	cmd.Env = getEnvironmentVars()
	cmd.Env = append(cmd.Env, fmt.Sprintf("HOME=%s", getHomeDir(t.Repository, t.Template.ID)))
	cmd.Env = append(cmd.Env, fmt.Sprintf("PWD=%s", cmd.Dir))

	if environmentVars != nil {
		cmd.Env = append(cmd.Env, environmentVars...)
	}

	cmd.SysProcAttr = util.Config.GetAppSysProcAttr()

	return cmd
}

func (t *TerraformApp) GetFullPath() string {
	return path.Join(t.Repository.GetFullPath(t.Template.ID), strings.TrimPrefix(t.Template.Playbook, "/"))
}

func (t *TerraformApp) SetLogger(logger task_logger.Logger) task_logger.Logger {
	logger.AddStatusListener(func(status task_logger.TaskStatus) {
		t.statusMu.Lock()
		t.status = status
		t.statusMu.Unlock()
	})

	t.Logger = logger
	return logger
}

func (t *TerraformApp) init(environmentVars []string, keyInstaller AccessKeyInstaller, params *db.TerraformTaskParams, extraArgs []string) error {

	keyInstallation, err := keyInstaller.Install(t.Inventory.SSHKey, db.AccessKeyRoleGit, t.Logger)
	if err != nil {
		return err
	}

	defer func() {
		if err := keyInstallation.Destroy(); err != nil {
			log.WithFields(log.Fields{
				"context": "app.terraform.init",
				"key_id":  t.Inventory.SSHKey.ID,
			}).WithError(err).Error("failed to destroy key")
		}
	}()

	args := []string{"init"}

	if params.Upgrade {
		args = append(args, "-upgrade")
	}

	if params.Reconfigure {
		args = append(args, "-reconfigure")
	} else {
		args = append(args, "-migrate-state")
	}

	// Add extra args specific to init stage
	if extraArgs != nil {
		args = append(args, extraArgs...)
	}

	cmd := t.makeCmd(t.Name, args, environmentVars)
	cmd.Env = append(cmd.Env, keyInstallation.GetGitEnv()...)
	return t.runInit(cmd)
}

// stdin must not block cmd.Wait when init exits silently, or when an error
// message changes between Terraform, OpenTofu and Terragrunt versions.
func (t *TerraformApp) runInit(cmd *exec.Cmd) error {
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	defer stdin.Close()
	finishLog := t.Logger.LogCmd(cmd)
	defer finishLog()

	prompt := make(chan struct{})
	var once sync.Once
	t.Logger.AddLogListener(func(_ time.Time, msg string) {
		if strings.Contains(msg, "Do you want to copy ") {
			once.Do(func() { close(prompt) })
		}
	})

	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-prompt:
		t.Logger.SetStatus(task_logger.TaskWaitingConfirmation)
	}

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case err := <-done:
			return err
		case <-ticker.C:
			status := t.getStatus()
			if status == task_logger.TaskStoppingStatus || status.IsFinished() {
				_ = stdin.Close()
				return <-done
			}
			if status != task_logger.TaskConfirmed && status != task_logger.TaskRejected {
				continue
			}
			answer := "no\n"
			if status == task_logger.TaskConfirmed {
				answer = "yes\n"
			}
			_, writeErr := io.WriteString(stdin, answer)
			_ = stdin.Close()
			t.Logger.SetStatus(task_logger.TaskRunningStatus)
			return errors.Join(<-done, writeErr)
		}
	}
}

func (t *TerraformApp) isWorkspacesSupported(environmentVars []string) bool {
	args := []string{"workspace", "list"}

	cmd := t.makeCmd(t.Name, args, environmentVars)
	err := cmd.Run()

	return err == nil
}

func (t *TerraformApp) selectWorkspace(workspace string, environmentVars []string) error {
	args := []string{"workspace", "select", "-or-create=true", workspace}
	cmd := t.makeCmd(t.Name, args, environmentVars)
	finishLog := t.Logger.LogCmd(cmd)
	defer finishLog()

	err := cmd.Start()
	if err != nil {
		return err
	}

	err = cmd.Wait()
	if err != nil {
		return err
	}

	return nil
}

func (t *TerraformApp) Clear() {
	if t.backendFilename == "" {
		return
	}

	filename := t.backendFilename
	t.backendFilename = ""
	err := os.Remove(path.Join(t.GetFullPath(), filename))
	if os.IsNotExist(err) {
		err = nil
	}
	if err != nil {
		log.WithError(err).WithFields(log.Fields{
			"context": "terraform",
			"task_id": t.Template.ID,
		}).Warn("Unable to remove backend file")
	}
}

type TerraformInstallRequirementsArgs struct {
	LocalAppInstallingArgs
	InitArgs []string // Stage-specific args for init
}

func (t *TerraformApp) InstallRequirements(args LocalAppInstallingArgs) (err error) {
	return t.InstallRequirementsWithInitArgs(args, nil)
}

func (t *TerraformApp) InstallRequirementsWithInitArgs(args LocalAppInstallingArgs, initArgs []string) (err error) {

	tpl := args.TplParams.(*db.TerraformTemplateParams)
	p := args.Params.(*db.TerraformTaskParams)

	if tpl.OverrideBackend {
		if err = tpl.ValidateBackendFilename(); err != nil {
			return
		}
		backendFilename := "backend.tf"
		if tpl.BackendFilename != "" {
			backendFilename = tpl.BackendFilename
		}

		backendFile := path.Join(t.GetFullPath(), backendFilename)
		if info, statErr := os.Lstat(backendFile); statErr == nil && info.Mode()&os.ModeSymlink != 0 {
			return errors.New("backend file must not be a symbolic link")
		}
		// Static repositories point at the user's directory, not a disposable checkout.
		flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
		if t.Repository.GetType() == db.RepositoryLocal {
			flags |= os.O_EXCL
		}
		file, openErr := os.OpenFile(backendFile, flags, 0644)
		if errors.Is(openErr, os.ErrExist) {
			return errors.New("backend file already exists in local repository, choose an unused filename")
		}
		if openErr != nil {
			return openErr
		}
		t.backendFilename = backendFilename
		_, writeErr := file.WriteString("terraform {\n  backend \"http\" {\n  }\n}\n")
		err = errors.Join(writeErr, file.Close())
		if err != nil {
			t.Clear()
			return
		}
	}

	if err = t.init(args.EnvironmentVars, args.Installer, p, initArgs); err != nil {
		return
	}

	workspace := "default"

	if t.Inventory.Inventory != "" {
		workspace = t.Inventory.Inventory
	}

	if !t.isWorkspacesSupported(args.EnvironmentVars) {
		t.Logger.Log("Workspaces are not supported, skipping workspace selection")
		return
	}

	t.Logger.Logf("Selecting workspace \"%s\"", workspace)
	err = t.selectWorkspace(workspace, args.EnvironmentVars)
	return
}

func (t *TerraformApp) Plan(args []string, environmentVars []string, inputs map[string]string, stopCh <-chan struct{}) error {
	planArgs := []string{"plan"}
	planArgs = append(planArgs, args...)
	cmd := t.makeCmd(t.Name, planArgs, environmentVars)
	cmd.WaitDelay = 250 * time.Millisecond
	finishLog := t.Logger.LogCmd(cmd)
	defer finishLog()

	var noChanges atomic.Bool
	t.Logger.AddLogListener(func(new time.Time, msg string) {
		if strings.Contains(msg, "No changes.") {
			noChanges.Store(true)
		}
	})

	cmd.Stdin = strings.NewReader("")
	err := runCommand(cmd, stopCh, t.Logger)
	finishLog()
	t.PlanHasNoChanges = noChanges.Load()
	if errors.Is(err, exec.ErrWaitDelay) {
		t.Logger.Logf("terraform command output draining exceeded %s and was stopped", cmd.WaitDelay)
		return nil
	}
	return err
}

func (t *TerraformApp) Apply(args []string, environmentVars []string, inputs map[string]string, stopCh <-chan struct{}) error {
	applyArgs := []string{"apply", "-auto-approve"}
	applyArgs = append(applyArgs, args...)
	cmd := t.makeCmd(t.Name, applyArgs, environmentVars)
	cmd.WaitDelay = 250 * time.Millisecond
	finishLog := t.Logger.LogCmd(cmd)
	defer finishLog()
	cmd.Stdin = strings.NewReader("")
	err := runCommand(cmd, stopCh, t.Logger)
	finishLog()
	if errors.Is(err, exec.ErrWaitDelay) {
		t.Logger.Logf("terraform command output draining exceeded %s and was stopped", cmd.WaitDelay)
		return nil
	}
	return err
}

func (t *TerraformApp) Run(args LocalAppRunningArgs) error {
	planArgs, ok := args.CliArgs["plan"]
	if !ok {
		planArgs = args.CliArgs["default"]
	}
	applyArgs, ok := args.CliArgs["apply"]
	if !ok {
		applyArgs = args.CliArgs["default"]
	}

	err := t.Plan(planArgs, args.EnvironmentVars, args.Inputs, args.StopCh)
	if err != nil {
		return err
	}

	// A plan may handle SIGTERM and exit successfully; do not interpret that as
	// normal completion or continue to the next Terraform stage.
	select {
	case <-args.StopCh:
		return nil
	default:
	}

	params := args.TaskParams.(*db.TerraformTaskParams)
	tplParams := args.TemplateParams.(*db.TerraformTemplateParams)

	if t.PlanHasNoChanges || params.Plan {
		t.Logger.SetStatus(task_logger.TaskSuccessStatus)
		return nil
	}

	if tplParams.AutoApprove || tplParams.AllowAutoApprove && params.AutoApprove {
		t.Logger.SetStatus(task_logger.TaskRunningStatus)
		return t.Apply(applyArgs, args.EnvironmentVars, args.Inputs, args.StopCh)
	}

	t.Logger.SetStatus(task_logger.TaskWaitingConfirmation)

	for {
		select {
		case <-args.StopCh:
			return nil
		case <-time.After(100 * time.Millisecond):
		}
		if t.getStatus().IsFinished() ||
			t.getStatus() == task_logger.TaskConfirmed ||
			t.getStatus() == task_logger.TaskRejected ||
			t.getStatus() == task_logger.TaskStoppingStatus {
			break
		}
	}

	switch t.getStatus() {
	case task_logger.TaskRejected:
		t.Logger.SetStatus(task_logger.TaskFailStatus)
	case task_logger.TaskConfirmed:
		t.Logger.SetStatus(task_logger.TaskRunningStatus)
		return t.Apply(applyArgs, args.EnvironmentVars, args.Inputs, args.StopCh)
	}

	return nil
}
