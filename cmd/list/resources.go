package list

import (
	"fmt"
	"systemintegrationtest/resources/core"

	"github.com/spf13/cobra"
)

// ResourceCmd ...
func resourceCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:   "resources",
		Short: "列出所有項目資源",
		Long:  "列出所有項目資源",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("All support resource for SIT:")
			fmt.Printf("\t%+v\n", core.Resources.Keys())

		},
	}
	return cmd
}
