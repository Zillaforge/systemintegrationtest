package make

import "github.com/spf13/cobra"

var _resourceName string
var _suiteNum int
var _suiteMidName string

func NewMakeCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use: "make",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}
	cmd.AddCommand(suiteCmd(), resourceCmd())
	return
}
