// Package cli builds the netease163 command tree on top of the netease163-cli library.
package cli

import (
	"github.com/spf13/cobra"
)

// Build metadata, set via -ldflags at release time.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// Root builds the root command and its subtree.
func Root() *cobra.Command {
	root := &cobra.Command{
		Use:   "netease163",
		Short: "Browse NetEase 163 news articles (网易新闻)",
		Long: `Browse NetEase 163 news articles (网易新闻)

This is a fresh scaffold. Add your commands here on top of the netease163-cli
library package, then wire them into Root with root.AddCommand.`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.AddCommand(newVersionCmd())
	// TODO: root.AddCommand(newGetCmd()), etc.
	return root
}
