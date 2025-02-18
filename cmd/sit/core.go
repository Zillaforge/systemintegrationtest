package sit

import (
	"fmt"
	"strings"
	ctl "systemintegrationtest/controller"
	"systemintegrationtest/modules/report"
	"systemintegrationtest/resources/core"

	"github.com/spf13/cobra"
)

func NewSITCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use: "sit",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}
	cmd.AddCommand(runCmd(), singleCmd())
	return
}

func verboselog(res string, out []core.VerboseLog) {
	for _, vlog := range out {
		switch vlog.Action {
		case core.Start:
			fmt.Printf(">>> Start %s/%s : %s\n", res, vlog.CaseName, vlog.Output)
		case core.Pass, core.Fail, core.Skip:
			fmt.Printf("\t===> %s\t%s\t(elapsed: %.2fms)\n", strings.ToUpper(string(vlog.Action)), vlog.FuncName, vlog.Elapsed)
		case core.Error:
			fmt.Println(vlog.Output)
		case core.Summary:
			fmt.Printf(">>> Summary %s/%s %s\n\n", res, vlog.CaseName, strings.ToUpper(vlog.Output))
		}
	}
}

func generateReport(res string, out *ctl.RunResourceOutput) {
	generateInput := &report.GenerateReportInput{
		Resource:   res,
		ExecuteLog: out.Verbose,
		StartTime:  out.StartTime,
		EndTime:    out.EndTime,
	}
	report.GenerateReport(generateInput)
}
