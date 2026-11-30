//go:build !windows

package fileutil

import "os"

func replaceFileAtomicallyPlatform(tempPath, targetPath string) error {
	return os.Rename(tempPath, targetPath)
}
