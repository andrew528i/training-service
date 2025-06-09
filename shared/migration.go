package shared

import (
	"os"
	"path"
	"path/filepath"
)

const maxParentDirectoryDepth = 5

func MigrationDirectory(dialect string) (string, error) {
	pathBuf := path.Join("migration", dialect)
	for range maxParentDirectoryDepth {
		if _, err := os.Stat(pathBuf); err == nil {
			return filepath.Abs(pathBuf)
		}
		pathBuf = path.Join("../", pathBuf)
	}
	return "", ErrMigrationDirectoryNotFound
}
