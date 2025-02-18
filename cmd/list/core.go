package list

import "github.com/spf13/cobra"

func NewListCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use: "list",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}
	cmd.AddCommand(resourceCmd(), suitesCmd())
	return
}
