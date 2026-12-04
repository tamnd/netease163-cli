package cli

import (
	"github.com/spf13/cobra"
)

// hotCmd returns the hot command.
func (a *App) hotCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "hot",
		Short: "Show today's hot/trending NetEase 163 articles",
		Long:  `Fetch and display today's trending articles from the NetEase 163 hot feed.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching hot articles...")
			articles, err := a.client.Hot(cmd.Context(), n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(articles, len(articles))
		},
	}
}
