package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Repo is the set of files the checks read: paths relative to the root, with forward slashes,
// sorted.
type Repo struct {
	root  string
	files []string
}

// LoadRepo lists the files git tracks in the repository holding dir, plus the untracked files
// it does not ignore, leaving out those deleted from the working tree.
func LoadRepo(dir string) (*Repo, error) {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil, fmt.Errorf("finding the repository root: %w", err)
	}
	root := strings.TrimSpace(string(out))

	out, err = exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		return nil, fmt.Errorf("listing files: %w", err)
	}

	var files []string
	for file := range strings.SplitSeq(string(out), "\x00") {
		if file == "" {
			continue
		}
		if _, err := os.Lstat(filepath.Join(root, file)); err == nil {
			files = append(files, file)
		}
	}

	return newRepo(root, files), nil
}

// WalkRepo lists every file beneath root. Tests use it on a directory that is not a
// repository.
func WalkRepo(root string) (*Repo, error) {
	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		rel, err := filepath.Rel(root, p)
		files = append(files, filepath.ToSlash(rel))
		return err
	})

	return newRepo(root, files), err
}

func newRepo(root string, files []string) *Repo {
	slices.Sort(files)
	return &Repo{root: root, files: slices.Compact(files)}
}

// Files returns the files beneath dir, or every file when dir is empty, whose names end with
// suffix.
func (r *Repo) Files(dir, suffix string) []string {
	var matched []string
	for _, file := range r.files {
		if (dir == "" || strings.HasPrefix(file, dir+"/")) && strings.HasSuffix(file, suffix) {
			matched = append(matched, file)
		}
	}

	return matched
}

// Exists reports whether p is a file or a directory holding one.
func (r *Repo) Exists(p string) bool {
	p = strings.TrimSuffix(path.Clean(p), "/")
	if p == "." {
		return true
	}

	return slices.ContainsFunc(r.files, func(file string) bool {
		return file == p || strings.HasPrefix(file, p+"/")
	})
}

// Read returns the contents of a file, or nothing when it cannot be read.
func (r *Repo) Read(p string) string {
	contents, err := os.ReadFile(filepath.Join(r.root, filepath.FromSlash(p)))
	if err != nil {
		return ""
	}

	return string(contents)
}

// Readlink returns what the symlink at p points to, or nothing when p is not a symlink.
func (r *Repo) Readlink(p string) string {
	target, err := os.Readlink(filepath.Join(r.root, filepath.FromSlash(p)))
	if err != nil {
		return ""
	}

	return filepath.ToSlash(target)
}

// TopLevel returns the names of the directories at the root.
func (r *Repo) TopLevel() []string {
	var dirs []string
	for _, file := range r.files {
		if dir, _, ok := strings.Cut(file, "/"); ok && !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}

	return dirs
}
