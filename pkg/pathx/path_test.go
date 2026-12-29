package pathx_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/berquerant/pneutrinoutil/pkg/pathx"
	"github.com/stretchr/testify/assert"
)

func TestEnsure(t *testing.T) {
	t.Run("EnsureDir", func(t *testing.T) {
		root := t.TempDir()
		dir := filepath.Join(root, "dir")

		for _, tc := range []struct {
			title    string
			action   func() error
			wantType pathx.ExistType
		}{
			{
				title:    "initial state is not exist",
				action:   func() error { return nil },
				wantType: pathx.EnotExist,
			},
			{
				title:    "create dir",
				action:   func() error { return pathx.EnsureDir(dir) },
				wantType: pathx.Edir,
			},
			{
				title:    "create existing dir is idempotent",
				action:   func() error { return pathx.EnsureDir(dir) },
				wantType: pathx.Edir,
			},
		} {
			t.Run(tc.title, func(t *testing.T) {
				assert.Nil(t, tc.action())
				assert.Equal(t, tc.wantType, pathx.Exist(dir))
			})
		}
	})
}

func TestExist(t *testing.T) {
	root := t.TempDir()

	t.Run("dir", func(t *testing.T) {
		assert.Equal(t, pathx.Edir, pathx.Exist(root))
	})
	t.Run("not exist", func(t *testing.T) {
		assert.Equal(t, pathx.EnotExist, pathx.Exist(filepath.Join(root, "notExist")))
	})
	t.Run("file", func(t *testing.T) {
		pwd, err := os.Getwd()
		assert.Nil(t, err)
		assert.Equal(t, pathx.Efile, pathx.Exist(filepath.Join(pwd, "path_test.go")))
	})
}

func TestBasename(t *testing.T) {
	for _, tc := range []struct {
		title string
		path  string
		want  string
	}{
		{
			title: "no dots",
			path:  "filename",
			want:  "filename",
		},
		{
			title: "one dots",
			path:  "filename.log",
			want:  "filename",
		},
		{
			title: "two dots",
			path:  "filename.log.gz",
			want:  "filename.log",
		},
	} {
		t.Run(tc.title, func(t *testing.T) {
			assert.Equal(t, tc.want, pathx.Basename(tc.path))
		})
	}
}
