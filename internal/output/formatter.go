package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"gitfame/internal/stats"
)

func Print(res []stats.AuthorStats, format string) error {
	switch format {
	case "csv":
		w := csv.NewWriter(os.Stdout)
		_ = w.Write([]string{"Name", "Lines", "Commits", "Files"})
		for _, r := range res {
			_ = w.Write([]string{r.Name, fmt.Sprint(r.LinesCount), fmt.Sprint(r.CommitsCount), fmt.Sprint(r.FilesCount)})
		}
		w.Flush()
	case "json":
		d, _ := json.Marshal(res)
		fmt.Println(string(d))
	case "json-lines":
		for _, r := range res {
			d, _ := json.Marshal(r)
			fmt.Println(string(d))
		}
	default:
		tw := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)
		fmt.Fprintln(tw, "Name\tLines\tCommits\tFiles")
		for _, r := range res {
			fmt.Fprintf(tw, "%s\t%d\t%d\t%d\n", r.Name, r.LinesCount, r.CommitsCount, r.FilesCount)
		}
		tw.Flush()
	}
	return nil
}
