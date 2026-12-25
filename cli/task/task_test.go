package task_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/berquerant/pneutrinoutil/cli/task"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnvExpand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		env    task.Env
		target string
		want   string
	}{
		{
			name:   "simple variable",
			env:    task.Env{"FOO": "bar"},
			target: "x-${FOO}-y",
			want:   "x-bar-y",
		},
		{
			name:   "chained expansion",
			env:    task.EnvFromSlice([]string{"A=1", "B=$A/2", "C=${B}/3"}),
			target: "$C",
			want:   "1/2/3",
		},
		{
			name:   "missing variables keep original syntax",
			env:    task.Env{"KNOWN": "ok"},
			target: "$KNOWN $UNKNOWN ${ALSO_UNKNOWN}",
			want:   "ok $UNKNOWN ${ALSO_UNKNOWN}",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, tc.env.Expand(tc.target))
		})
	}
}

func TestExecutableTasksString(t *testing.T) {
	t.Parallel()

	tasks := task.NewTasks().Add(task.NewTask("hello", `echo "${MSG}"`))
	env := task.Env{"MSG": `a"b`}
	et := task.NewExecutableTasks(tasks, env, "hello")

	got := et.String()
	assert.Contains(t, got, `MSG="a\"b"`)
	assert.Contains(t, got, "hello() {\necho \"${MSG}\"\n}")
	assert.Contains(t, got, "\nhello\n")
}

func TestExecutableTasksRun(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		script     string
		env        task.Env
		wantStdout string
		wantStderr string
		wantErr    bool
	}{
		{
			name:       "captures stdout and stderr with expanded env",
			script:     "echo out-${VAL}\necho err-${VAL} >&2\npwd",
			env:        task.Env{"VAL": "ok"},
			wantStdout: "out-ok\n",
			wantStderr: "err-ok\n",
		},
		{
			name:    "returns error on nonzero exit",
			script:  "exit 1",
			env:     task.NewEnv(),
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr bytes.Buffer
			tasks := task.NewTasks().Add(task.NewTask("run_test", tc.script))
			et := task.NewExecutableTasks(tasks, tc.env, "run_test")

			err := et.Run(context.Background(), "bash", t.TempDir(), &stdout, &stderr)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Contains(t, stdout.String(), tc.wantStdout)
			assert.Equal(t, tc.wantStderr, stderr.String())
		})
	}
}
