package make

import (
	"bytes"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"systemintegrationtest/resources/core"
	"text/template"

	"github.com/spf13/cobra"
)

func suiteCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use: "suite",
		Run: func(cmd *cobra.Command, args []string) {
			if _suiteNum != 0 {
				suite()
			}
			makeInit(_resourceName, "templates/suites", "suites.go.tpl", fmt.Sprintf("resources/%s", _resourceName))
		},
	}
	cmd.PersistentFlags().StringVar(&_resourceName, "resource", "", "list suites of resource")
	cmd.PersistentFlags().IntVar(&_suiteNum, "num", 0, "set suite number")
	cmd.PersistentFlags().StringVar(&_suiteMidName, "name", "", "set middle of suite name")
	cmd.MarkPersistentFlagRequired("resource")
	return
}

func suite() {
	_resourceName = strings.ToLower(_resourceName)
	if _, ok := core.Resources.Get(_resourceName); !ok {
		fmt.Println("can't find resource", _resourceName)
		os.Exit(2)
		return
	}
	var filepaths = []string{"templates/suite/core.go.tpl", "templates/suite/README.md.tpl"}
	var tpls []*template.Template
	for _, file := range filepaths {
		if ok, _ := exists(file); !ok {
			fmt.Println("can't find template on", file)
			os.Exit(2)
			return
		}

		tpl, err := suiteTemplate(file)
		if err != nil {
			fmt.Println("read template of suite fail on", file)
			os.Exit(2)
			return
		}
		tpls = append(tpls, tpl)
	}

	data := struct {
		Resource                string
		Name                    string
		SuiteNameLower          string
		SuiteNameUpperCamelCase string
		SuiteNum                string
		PackagePath             string
	}{
		Resource:                _resourceName,
		SuiteNameLower:          fmt.Sprintf("suite%s%06d", strings.ToLower(_suiteMidName), _suiteNum),
		SuiteNameUpperCamelCase: fmt.Sprintf("Suite%s%06d", _suiteMidName, _suiteNum),
		SuiteNum:                fmt.Sprintf("%s%05d", _suiteMidName, _suiteNum),
		PackagePath:             fmt.Sprintf("resources/%s/%s", _resourceName, fmt.Sprintf("suite%s%06d", strings.ToLower(_suiteMidName), _suiteNum)),
	}

	if ok, _ := exists(data.PackagePath); ok {
		fmt.Printf("%s package is exist\n", data.PackagePath)
		os.Exit(2)
		return
	}

	os.MkdirAll(data.PackagePath, os.ModePerm)
	fmt.Println("Created new package folders", data.PackagePath, "on", data.Resource)

	for idx, tpl := range tpls {
		var report bytes.Buffer
		tpl.Execute(&report, data)

		filename := filepath.Join(data.PackagePath, strings.ReplaceAll(strings.ReplaceAll(filepaths[idx], "templates/suite/", ""), ".tpl", ""))
		f, _ := os.Create(filename)
		f.WriteString(report.String())
		f.Close()
		fmt.Println("Created new suite", filename, "on", data.Resource)
	}

}

func exists(name string) (bool, error) {
	_, err := os.Stat(name)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func suiteTemplate(name string) (tpl *template.Template, err error) {
	tpl = template.New("SITSuite")
	b, __err := ioutil.ReadFile(name)
	if __err != nil {
		return nil, __err
	}
	tpl, __err = tpl.Parse(string(b))
	if __err != nil {
		return nil, __err
	}
	return tpl, nil
}
