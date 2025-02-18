package list

import (
	"fmt"
	"os"
	"systemintegrationtest/resources/core"

	"github.com/spf13/cobra"
)

var _resourceName string

// suitesCmd ...
func suitesCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:   "suites",
		Short: "列出所有測試項目",
		Long:  "列出所有測試項目",
		Run: func(cmd *cobra.Command, args []string) {
			if _, ok := core.Resources.Get(_resourceName); !ok {
				fmt.Println("can't find resource", _resourceName)
				os.Exit(2)
				return
			}
			suites, _ := core.Resources.Get(_resourceName)
			for _, suiteName := range suites.Keys() {
				suite, _ := suites.Get(suiteName)
				fmt.Printf("%s (%s/%s)\n", suite.GetReadme().Title(), suite.ResourceName(), suite.SuiteName())
			}
		},
	}
	cmd.PersistentFlags().StringVar(&_resourceName, "resource", "", "list suites of resource")
	cmd.MarkPersistentFlagRequired("resource")
	return cmd
}
