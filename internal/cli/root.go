package cli

import "github.com/spf13/cobra"

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "gtor",
		Short: "Implement torrent-client in terminal",
	}

	rootCmd.AddCommand(NewInfoCmd())

	return rootCmd
}
