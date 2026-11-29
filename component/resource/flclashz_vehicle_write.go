package resource

import (
	"os"
	"path/filepath"
)

// Scoped provider data is parsed before this method is called. Never
// truncate the previous cache in place: a failed write must preserve it.
func writeScopedHTTPVehicle(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, filepath.Base(path)+".provider-*.tmp")
	if err != nil {
		return err
	}
	staged := file.Name()
	defer os.Remove(staged)
	_, err = file.Write(data)
	if err == nil {
		err = file.Chmod(fileMode)
	}
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(staged, path)
}
