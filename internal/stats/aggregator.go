package stats

import (
	"bufio"
	"bytes"
	"path/filepath"
	"strings"
	"sync"

	"gitfame/internal/git"
)

type AuthorStats struct {
	Name         string `json:"name"`
	LinesCount   int    `json:"lines"`
	CommitsCount int    `json:"commits"`
	FilesCount   int    `json:"files"`
}

type authorData struct {
	lines   int
	commits map[string]struct{}
	files   map[string]struct{}
}

func FilterFiles(files []string, exts map[string]bool, exclude, restrict []string) []string {
	var filtered []string
	for _, f := range files {
		if len(exts) > 0 {
			matched := false
			for e := range exts {
				if strings.HasSuffix(f, e) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		if len(restrict) > 0 {
			matched := false
			for _, p := range restrict {
				if ok, _ := filepath.Match(p, f); ok {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		excluded := false
		for _, p := range exclude {
			if ok, _ := filepath.Match(p, f); ok {
				excluded = true
				break
			}
		}
		if excluded {
			continue
		}
		filtered = append(filtered, f)
	}
	return filtered
}

func CollectStats(repo, revision string, files []string, useCommitter bool) ([]AuthorStats, error) {
	results := make(map[string]*authorData)
	var mu sync.Mutex
	jobs := make(chan string, len(files))
	for _, f := range files {
		jobs <- f
	}
	close(jobs)

	wg := sync.WaitGroup{}
	workers := 8
	wg.Add(workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for f := range jobs {
				out, _ := git.Blame(repo, revision, f)
				local := make(map[string]*authorData)
				if len(out) == 0 {
					name, hash, _ := git.GetLastCommitAuthor(repo, revision, f, useCommitter)
					update(local, name, hash, f, 0)
				} else {
					parse(out, local, f, useCommitter)
				}
				mu.Lock()
				for n, d := range local {
					if _, ok := results[n]; !ok {
						results[n] = &authorData{commits: make(map[string]struct{}), files: make(map[string]struct{})}
					}
					results[n].lines += d.lines
					for c := range d.commits {
						results[n].commits[c] = struct{}{}
					}
					for fl := range d.files {
						results[n].files[fl] = struct{}{}
					}
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	var final []AuthorStats
	for n, d := range results {
		final = append(final, AuthorStats{n, d.lines, len(d.commits), len(d.files)})
	}
	return final, nil
}

func parse(data []byte, local map[string]*authorData, fname string, useCommitter bool) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	info := make(map[string]string)
	prefix := "author "
	if useCommitter {
		prefix = "committer "
	}
	for scanner.Scan() {
		line := scanner.Text()
		sha := strings.Split(line, " ")[0]
		if _, ok := info[sha]; !ok {
			for scanner.Scan() {
				meta := scanner.Text()
				if strings.HasPrefix(meta, prefix) {
					info[sha] = strings.TrimPrefix(meta, prefix)
				}
				if strings.HasPrefix(meta, "\t") {
					break
				}
			}
		} else {
			for scanner.Scan() {
				if strings.HasPrefix(scanner.Text(), "\t") {
					break
				}
			}
		}
		update(local, info[sha], sha, fname, 1)
	}
}

func update(l map[string]*authorData, n, s, f string, count int) {
	if _, ok := l[n]; !ok {
		l[n] = &authorData{commits: make(map[string]struct{}), files: make(map[string]struct{})}
	}
	l[n].lines += count
	l[n].commits[s] = struct{}{}
	l[n].files[f] = struct{}{}
}
