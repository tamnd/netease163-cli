package cli

import (
	"github.com/spf13/cobra"
)

// newsCmd returns the news command.
func (a *App) newsCmd() *cobra.Command {
	var channel string
	cmd := &cobra.Command{
		Use:   "news",
		Short: "List NetEase 163 news articles",
		Long:  `Fetch and display news articles from a NetEase 163 channel.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching %d articles from channel %q...", n, channel)
			articles, err := a.client.News(cmd.Context(), channel, n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(articles, len(articles))
		},
	}
	cmd.Flags().StringVar(&channel, "channel", "domestic", "news channel: domestic|society|industry|sports|entertainment|tech")
	return cmd
}
