package cli

import (
	"github.com/spf13/cobra"
)

// articleCmd returns the article command.
func (a *App) articleCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "article <docid|url>",
		Short: "Fetch full article content from NetEase 163",
		Long: `Fetch the full content of a NetEase 163 article by its docid or URL.

Examples:
  netease163 article KVACHDNB0514D3UH
  netease163 article https://www.163.com/dy/article/KVACHDNB0514D3UH.html`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a.progressf("fetching article %q...", args[0])
			detail, err := a.client.Article(cmd.Context(), args[0])
			if err != nil {
				return mapFetchErr(err)
			}
			return a.render(detail)
		},
	}
}
