package cli

import (
	"github.com/spf13/cobra"
)

// commentsCmd returns the comments command.
func (a *App) commentsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "comments <docid|url>",
		Short: "Show top comments for a NetEase 163 article",
		Long: `Fetch the most-liked comments for a NetEase 163 article.

Examples:
  netease163 comments KVACHDNB0514D3UH
  netease163 comments https://www.163.com/dy/article/KVACHDNB0514D3UH.html`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := a.effectiveLimit(0)
			a.progressf("fetching comments for %q...", args[0])
			comments, err := a.client.Comments(cmd.Context(), args[0], n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(comments, len(comments))
		},
	}
}
