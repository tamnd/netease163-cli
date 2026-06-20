package cli

import (
	"github.com/spf13/cobra"
)

// searchCmd returns the search command.
func (a *App) searchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search NetEase 163 news",
		Long: `Search NetEase News (so.163.com) and display matching articles.

Examples:
  netease163 search 人工智能
  netease163 search "科技新闻" -n 5`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := a.effectiveLimit(20)
			a.progressf("searching %q...", args[0])
			results, err := a.client.Search(cmd.Context(), args[0], n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(results, len(results))
		},
	}
}
