//go:build !solution

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"gitfame"
	"gitfame/internal/git"
	"gitfame/internal/output"
	"gitfame/internal/stats"

	"github.com/spf13/pflag"
)

type Language struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"`
	Extensions []string `json:"extensions"`
}

func main() {
	langData := gitfame.LangData
	repo := pflag.String("repository", ".", "")
	rev := pflag.String("revision", "HEAD", "")
	order := pflag.String("order-by", "lines", "")
	committer := pflag.Bool("use-committer", false, "")
	format := pflag.String("format", "tabular", "")
	exts := pflag.StringSlice("extensions", nil, "")
	langs := pflag.StringSlice("languages", nil, "")
	excl := pflag.StringSlice("exclude", nil, "")
	rest := pflag.StringSlice("restrict-to", nil, "")
	pflag.Parse()

	validFormats := map[string]bool{
		"tabular":    true,
		"csv":        true,
		"json":       true,
		"json-lines": true,
	}

	validOrders := map[string]bool{
		"lines":   true,
		"commits": true,
		"files":   true,
	}

	if !validFormats[*format] {
		fmt.Fprintf(os.Stderr, "invalid format: %s\n", *format)
		os.Exit(1)
	}

	if !validOrders[*order] {
		fmt.Fprintf(os.Stderr, "invalid order-by: %s\n", *order)
		os.Exit(1)
	}
	var langConfigs []Language
	_ = json.Unmarshal(langData, &langConfigs)
	lMap := make(map[string][]string)
	for _, l := range langConfigs {
		lMap[strings.ToLower(l.Name)] = l.Extensions
	}

	activeExts := make(map[string]bool)
	for _, e := range *exts {
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		activeExts[e] = true
	}
	for _, l := range *langs {
		if es, ok := lMap[strings.ToLower(l)]; ok {
			for _, e := range es {
				activeExts[e] = true
			}
		} else {
			fmt.Fprintf(os.Stderr, "warning: unknown language %s\n", l)
		}
	}

	files, err := git.ListFiles(*repo, *rev)
	if err != nil {
		os.Exit(1)
	}

	filtered := stats.FilterFiles(files, activeExts, *excl, *rest)
	results, err := stats.CollectStats(*repo, *rev, filtered, *committer)
	if err != nil {
		os.Exit(1)
	}

	sort.Slice(results, func(i, j int) bool {
		a, b := results[i], results[j]
		var cmp int
		switch *order {
		case "commits":
			cmp = compare(a.CommitsCount, b.CommitsCount)
		case "files":
			cmp = compare(a.FilesCount, b.FilesCount)
		default:
			cmp = compare(a.LinesCount, b.LinesCount)
		}
		if cmp != 0 {
			return cmp > 0
		}
		if a.LinesCount != b.LinesCount {
			return a.LinesCount > b.LinesCount
		}
		if a.CommitsCount != b.CommitsCount {
			return a.CommitsCount > b.CommitsCount
		}
		if a.FilesCount != b.FilesCount {
			return a.FilesCount > b.FilesCount
		}
		return a.Name < b.Name
	})

	_ = output.Print(results, *format)
}

func compare(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}
