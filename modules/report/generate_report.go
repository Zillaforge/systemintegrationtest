package report

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	cnt "systemintegrationtest/constants"
	"systemintegrationtest/resources/core"
	"text/template"
	"time"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

type GenerateReportInput struct {
	Resource   string
	ExecuteLog []core.VerboseLog
	StartTime  time.Time
	EndTime    time.Time
}

type GenerateReportOutput struct {
}

// 找到具有雙引號的字串
var doubleQuoteRegex = regexp.MustCompile(`"([^"]+)"`)

func GenerateReport(input *GenerateReportInput) (output *GenerateReportOutput, err error) {
	// setup template data
	data := SitCsvInfo{
		StartTime: input.StartTime.UTC().Format(time.RFC3339),
		EndTime:   input.EndTime.UTC().Format(time.RFC3339),
		Sits:      map[string]Sit{},
	}

	// 將執行的結果轉換成 template 需要的格式
	for _, vlog := range input.ExecuteLog {
		switch vlog.Action {
		case core.Start:
			data.Title = fmt.Sprintf("%s/%s : %s", input.Resource, vlog.CaseName, vlog.Output)
		case core.Pass, core.Fail, core.Skip:
			if sit, exists := data.Sits[vlog.FuncName]; exists {
				sit.Item = vlog.FuncName
				sit.Duration = fmt.Sprintf("%.2fms", vlog.Elapsed)
				sit.Result = strings.ToUpper(string(vlog.Action))
				data.Sits[vlog.FuncName] = sit
			} else {
				data.Sits[vlog.FuncName] = Sit{
					Item:     vlog.FuncName,
					Duration: fmt.Sprintf("%.2fms", vlog.Elapsed),
					Result:   strings.ToUpper(string(vlog.Action)),
				}
			}
		case core.Error:
			// 找到具有雙引號的字串並添加額外的雙引號
			modifiedInput := doubleQuoteRegex.ReplaceAllString(vlog.Output, `""$1""`)
			// 移除字串的前導和尾隨空白字元（包括空格、製表符和換行符）
			formattedOutput := strings.TrimSpace(modifiedInput)

			if sit, exists := data.Sits[vlog.FuncName]; exists {
				sit.Error = vlog.Output
				data.Sits[vlog.FuncName] = sit
			} else {
				data.Sits[vlog.FuncName] = Sit{
					Error: formattedOutput,
				}
			}
		case core.Summary:
		}
	}

	// get template path and parse
	reportPath := fmt.Sprintf("%s/sit_csv.tmpl", mviper.GetString("report.template_path"))
	t, err := template.ParseFiles(reportPath)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, "template.ParseFiles(...)"),
			zap.String("reportPath", reportPath),
		).Error(err.Error())
		return
	}

	// make sure folder exist
	if err = os.MkdirAll(mviper.GetString("report.temp_file_path"), os.ModePerm); err != nil {
		zap.L().With(
			zap.String(cnt.Module, "os.MkdirAll(...)"),
			zap.String("path", mviper.GetString("report.temp_file_path")),
		).Error(err.Error())
		return
	}

	// 不存在則建立; 存在則清空; 讀寫模式
	generatePath := filepath.Join(
		mviper.GetString("report.temp_file_path"),
		fmt.Sprintf("sit_%s_%s.csv", input.Resource, input.StartTime.UTC().Format("2006-01-02T15-04-05Z")),
	)
	file, err := os.Create(generatePath)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, "os.Create(...)"),
			zap.String("generatePath", generatePath),
		).Error(err.Error())
		return
	}
	defer file.Close()

	// 寫入UTF-8 BOM，防止中文亂碼
	file.WriteString("\xEF\xBB\xBF")

	// execute the template directly to the open file
	if err = t.Execute(file, data); err != nil {
		zap.L().With(
			zap.String(cnt.Module, "t.Execute(...)"),
			zap.Any("data", data),
		).Error(err.Error())
		return
	}

	return
}
