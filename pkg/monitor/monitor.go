package monitor

import "os"

func MonitorFolder(path string, ch chan string) {
}

func FindSubDirs(path string) ([]os.DirEntry, bool, error) {
	isLeaf := false
	entries, err := os.ReadDir(path)
	if err != nil {
		return []os.DirEntry{}, isLeaf, err
	}
	for _, v := range entries {
		if !v.IsDir() {
			isLeaf = true
		}
	}
	return entries, isLeaf, err
}
