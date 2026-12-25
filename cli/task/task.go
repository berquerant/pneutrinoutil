package task

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// Task is a named shell script function.
type Task struct {
	Name   string
	Script string
}

func NewTask(name, script string) *Task {
	return &Task{
		Name:   name,
		Script: script,
	}
}

func (t Task) String() string {
	return fmt.Sprintf("%s() {\n%s\n}", t.Name, t.Script)
}

type Tasks []*Task

func NewTasks() Tasks {
	return []*Task{}
}

func (t Tasks) Add(task *Task) Tasks {
	return append(t, task)
}

func (t Tasks) String() string {
	ss := make([]string, len(t))
	for i, x := range t {
		ss[i] = x.String()
	}
	return strings.Join(ss, "\n")
}

type ExecutableTasks struct {
	Tasks      Tasks
	Env        Env
	Entrypoint []string
}

func NewExecutableTasks(
	tasks Tasks,
	env Env,
	entrypoint ...string,
) *ExecutableTasks {
	return &ExecutableTasks{
		Tasks:      tasks,
		Env:        env,
		Entrypoint: entrypoint,
	}
}

func (t ExecutableTasks) String() string {
	return t.asString(true)
}

func (t ExecutableTasks) asString(dry bool) string {
	var b strings.Builder
	writeLine := func(f string, a ...any) {
		fmt.Fprintf(&b, f+"\n", a...)
	}

	if dry {
		for k, v := range t.Env {
			writeLine(`%s="%s"`, k, strings.ReplaceAll(v, `"`, `\"`))
		}
	}
	writeLine("%s", t.Tasks.String())
	writeLine("%s", strings.Join(t.Entrypoint, "\n"))

	return b.String()
}

// Run writes the expanded task script to a temporary file and executes it as a child process.
func (t ExecutableTasks) Run(ctx context.Context, shell, dir string, stdout, stderr io.Writer) error {
	scriptPath, err := writeScriptFile(t.Env.Expand(t.asString(false)))
	if err != nil {
		return fmt.Errorf("%w: prepare script file", err)
	}
	defer func() {
		_ = os.Remove(scriptPath)
	}()

	cmd := exec.CommandContext(ctx, shell, scriptPath)
	cmd.Dir = dir
	cmd.Env = t.Env.IntoSlice()
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd.Run()
}

// Exec writes the expanded task script to a temporary file and replaces the current process via execve(2).
func (t ExecutableTasks) Exec(shell, dir string) error {
	scriptPath, err := writeScriptFile(t.Env.Expand(t.asString(false)))
	if err != nil {
		return fmt.Errorf("%w: prepare script file", err)
	}

	bin, err := exec.LookPath(shell)
	if err != nil {
		return fmt.Errorf("%w: exec look path %s", err, shell)
	}
	if err := os.Chdir(dir); err != nil {
		return fmt.Errorf("%w: exec chdir %s", err, dir)
	}
	return syscall.Exec(bin, []string{shell, scriptPath}, t.Env.IntoSlice())
}

func writeScriptFile(content string) (string, error) {
	f, err := os.CreateTemp("", "pneutrinoutil-script-*")
	if err != nil {
		return "", err
	}
	name := f.Name()
	if _, err := f.WriteString(content); err != nil {
		_ = f.Close()
		_ = os.Remove(name)
		return "", err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(name)
		return "", err
	}
	if err := os.Chmod(name, 0755); err != nil {
		_ = os.Remove(name)
		return "", err
	}
	return name, nil
}
