package cli

import (
	"github.com/spf13/cobra"
)

// channelsCmd returns the channels command.
func (a *App) channelsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "channels",
		Short: "List available NetEase 163 news channels",
		RunE: func(cmd *cobra.Command, _ []string) error {
			channels := a.client.Channels()
			return a.renderOrEmpty(channels, len(channels))
		},
	}
}
