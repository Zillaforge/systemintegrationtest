package sit

import (
	"fmt"
	"os"
	"strings"
	"systemintegrationtest/controller"
	"systemintegrationtest/resources/core"

	"github.com/spf13/cobra"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/scheduler"
)

var (
	_resource string
	_suites   []string
	_regexp   string
)

// singleCmd ...
func singleCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:   "single",
		Short: "執行特定的SIT項目",
		Long:  "執行特定的SIT項目",
		Run: func(cmd *cobra.Command, args []string) {
			if res, ok := core.Resources[_resource]; ok {
				for _, suite := range _suites {
					if _, ok := res.Get(strings.ToLower(suite)); !ok {
						fmt.Printf("ERROR: suite(%s) is not found in resource(%s)\n", suite, _resource)
						os.Exit(2)
					}
				}

				if mviper.GetBool("tasks.enable") {
					task := scheduler.CreateSchedulerV2(mviper.GetString("tasks.schedule_time"))
					if err := task.Time().Do(runResource); err != nil {
						panic(fmt.Sprintf(
							"start runResource(cronExp: %s) failed: %s",
							mviper.GetString("tasks.schedule_time"),
							err.Error()))
					}
					task.Start()

					// 等待 task 執行
					for {
					}
				} else {
					runResource()
				}

			} else {
				fmt.Printf("ERROR: resource is not found: %s\n", _resource)
				os.Exit(2)
			}
		},
		PreRunE: func(cmd *cobra.Command, args []string) error {
			newSuites := []string{}
			for _, suite := range _suites {
				suite = strings.ToLower(suite)
				if !strings.HasPrefix(suite, "suite") {
					suite = "suite" + suite
				}
				numString := strings.TrimLeft(suite, "suite")
				switch {
				case len(numString) <= 6 && len(numString) > 0:
					suite = "suite" + fmt.Sprintf("%06s", numString)
				default:
					return fmt.Errorf("number of suite only support 1~6 digits")
				}
				newSuites = append(newSuites, suite)
			}
			_suites = newSuites
			return nil
		},
	}

	cmd.PersistentFlags().StringVarP(&_resource, "resource", "r", "false", "specific resource name")
	cmd.PersistentFlags().StringVar(&_regexp, "regexp", "", "可使用regex方法指定要跑的SIT")
	cmd.PersistentFlags().StringSliceVarP(&_suites, "suites", "s", []string{}, "specific suite names")
	cmd.MarkPersistentFlagRequired("resource")
	cmd.MarkPersistentFlagRequired("suites")
	return cmd
}

func runResource() {
	successful := []core.VerboseLog{}
	for _, suite := range _suites {
		in := &controller.RunResourceInput{
			Resource: _resource,
			Suite:    strings.ToLower(suite),
			Regexp:   _regexp,
		}
		out, _ := controller.RunResource(in)

		if strings.ToUpper(out.LastVerboseLog.Output) != "FAIL" {
			fmt.Println(_resource)
			successful = append(successful, out.LastVerboseLog)
		}
		verboselog(_resource, out.Verbose)
		generateReport(_resource, out)
	}

	if len(successful) != len(_suites) {
		os.Exit(1)
		return
	}
}
