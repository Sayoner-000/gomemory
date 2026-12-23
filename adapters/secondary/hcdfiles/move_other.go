//go:build unix && !darwin && !linux

package hcdfiles

func renameNoReplace(src, dst string) error {
	return linkAndRemove(src, dst)
}
