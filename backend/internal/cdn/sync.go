package cdn

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
)

// Logger is the part of logging.Logger Sync uses.
type Logger interface {
	Infof(format string, args ...any)
	Warnf(format string, args ...any)
}

// Stats counts what Sync did.
type Stats struct {
	Uploaded, Skipped, Dirs int
	Bytes                   int64
}

// Sync uploads every file under localDir to remoteDir (same relative
// paths), skipping files whose name already exists in the remote folder.
// Each remote folder is listed once. With dryRun nothing is created or
// uploaded; the stats say what would have been.
func Sync(c *Client, localDir, remoteDir string, dryRun bool, log Logger) (Stats, error) {
	var st Stats
	byDir := map[string][]string{} // relative dir -> file names
	err := filepath.WalkDir(localDir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(localDir, p)
		if err != nil {
			return err
		}
		dir := filepath.ToSlash(filepath.Dir(rel))
		byDir[dir] = append(byDir[dir], filepath.Base(rel))
		return nil
	})
	if err != nil {
		return st, err
	}
	dirs := make([]string, 0, len(byDir))
	for d := range byDir {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)

	for _, rel := range dirs {
		files := byDir[rel]
		sort.Strings(files)
		remote := path.Join(remoteDir, rel)
		existing, err := c.List(remote)
		if err != nil {
			return st, fmt.Errorf("listing %s: %w", remote, err)
		}
		var todo []string
		for _, f := range files {
			if existing[f] {
				st.Skipped++
			} else {
				todo = append(todo, f)
			}
		}
		st.Dirs++
		log.Infof("CDN %s: %d new, %d already there", remote, len(todo), len(files)-len(todo))
		if len(todo) == 0 || dryRun {
			if dryRun {
				st.Uploaded += len(todo)
			}
			continue
		}
		if len(existing) == 0 {
			if err := c.MkdirAll(remote); err != nil {
				return st, err
			}
		}
		for _, f := range todo {
			lp := filepath.Join(localDir, filepath.FromSlash(rel), f)
			fh, err := os.Open(lp)
			if err != nil {
				return st, err
			}
			info, _ := fh.Stat()
			err = c.Store(path.Join(remote, f), fh)
			fh.Close()
			if err != nil {
				return st, fmt.Errorf("uploading %s: %w", lp, err)
			}
			st.Uploaded++
			if info != nil {
				st.Bytes += info.Size()
			}
		}
	}
	return st, nil
}
