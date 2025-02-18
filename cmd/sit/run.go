package sit

import (
	"systemintegrationtest/controller"
	"systemintegrationtest/resources/core"

	"github.com/spf13/cobra"
)

var (
	_runAll bool
)

// RunCmd ...
func runCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:   "run",
		Short: "執行SIT測向",
		Long:  "執行SIT測向",
		Run: func(cmd *cobra.Command, args []string) {
			if _runAll {
				for res, suites := range core.Resources {
					for _, suiteName := range suites.Keys() {
						if _resource != "" && res != _resource {
							continue
						}
						in := &controller.RunResourceInput{
							Resource: res,
							Suite:    suiteName,
						}
						out, _ := controller.RunResource(in)
						verboselog(res, out.Verbose)
					}
				}
			}
		},
	}
	cmd.PersistentFlags().BoolVar(&_runAll, "all", false, "run all resources and suites")
	cmd.PersistentFlags().StringVarP(&_resource, "resource", "r", "false", "specific resource name")
	return cmd
}
