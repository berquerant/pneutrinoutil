package pathx

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

const defaultDirPermission = 0755

func EnsureDir(path string) error {
	slog.Debug("EnsureDir", slog.String("path", path))
	return os.MkdirAll(path, defaultDirPermission)
}

type ExistType int

const (
	Eunknown ExistType = iota
	EnotExist
	Edir
	Efile
)

func Exist(path string) ExistType {
	slog.Debug("Exist", slog.String("path", path))

	info, err := os.Stat(path)
	switch {
	case err == nil:
		if info.IsDir() {
			return Edir
		}
		return Efile
	case os.IsNotExist(err):
		return EnotExist
	default:
		return Eunknown
	}
}

func Basename(path string) string {
	b := filepath.Base(path)
	return strings.TrimSuffix(b, filepath.Ext(b))
}

func UserHomeDirOr(defaultDir string) string {
	if x, err := os.UserHomeDir(); err == nil {
		return x
	}
	return defaultDir
}
