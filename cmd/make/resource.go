package make

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

const (
	_initImportFolderName = "suites"
	_initImportTemplate   = "init.go.tpl"
)

func resourceCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use: "resource",
		Run: func(cmd *cobra.Command, args []string) {
			if _resourceName != "" {
				makeInit(_resourceName, "templates/suites", "suites.go.tpl", fmt.Sprintf("resources/%s", _resourceName))
			}
			makeInit("resources", "templates/suites", "resources.go.tpl", "resources")
		},
	}

	cmd.PersistentFlags().StringVar(&_resourceName, "resource", "", "list suites of resource")
	return
}

func initImport(packageName string, tplPath string, tplName string, subPkgPath string) {
	packageName = strings.ToLower(packageName)
	file := filepath.Join(tplPath, tplName)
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

	data := struct {
		PackageName    string
		SubPackagePath string
		Imports        []string
	}{
		PackageName:    _initImportFolderName,
		SubPackagePath: subPkgPath,
	}

	suiteDirs, _ := ioutil.ReadDir(data.SubPackagePath)
	for _, fileInfo := range suiteDirs {
		filename := filepath.Join(data.SubPackagePath, _initImportFolderName, fmt.Sprintf("%s.go", fileInfo.Name()))
		if !fileInfo.IsDir() {
			continue
		}

		if ok, _ := exists(filename); ok {
			continue
		}

		switch fileInfo.Name() {
		case "core", _initImportFolderName:
			continue
		default:
			data.Imports = []string{path.Join("systemintegrationtest", data.SubPackagePath, fileInfo.Name())}
		}

		initFolder := filepath.Join(subPkgPath, _initImportFolderName)
		if ok, _ := exists(initFolder); !ok {
			os.MkdirAll(initFolder, os.ModePerm)
			fmt.Println("Created new package folders", initFolder, "on", packageName)
		}

		var report bytes.Buffer
		tpl.Execute(&report, data)
		f, _ := os.Create(filename)
		f.WriteString(report.String())
		f.Close()
		fmt.Println("Created new import", filename, "on", packageName)
	}
}

func makeInit(packageName string, tplPath string, tplName string, subPkgPath string) {
	initImport(packageName, tplPath, _initImportTemplate, subPkgPath)

	packageName = strings.ToLower(packageName)
	file := filepath.Join(tplPath, tplName)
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

	data := struct {
		PackageName    string
		SubPackagePath string
		InitFolder     string
		Imports        []string
	}{
		PackageName:    packageName,
		SubPackagePath: subPkgPath,
		InitFolder:     _initImportFolderName,
		Imports:        make([]string, 0),
	}

	suiteDirs, _ := ioutil.ReadDir(data.SubPackagePath)
	for _, fileInfo := range suiteDirs {
		if fileInfo.IsDir() {
			switch fileInfo.Name() {
			case "core", _initImportFolderName:
			default:
				importName := path.Join("systemintegrationtest", data.SubPackagePath, fileInfo.Name())
				data.Imports = append(data.Imports, importName)
			}
		}
	}

	if ok, _ := exists(data.SubPackagePath); !ok {
		os.MkdirAll(data.SubPackagePath, os.ModePerm)
		fmt.Println("Created new package folders", data.SubPackagePath, "on", data.PackageName)
	}

	var report bytes.Buffer
	tpl.Execute(&report, data)
	filename := fmt.Sprintf("%s/%s", subPkgPath, strings.ReplaceAll(tplName, ".tpl", ""))
	f, _ := os.Create(filename)
	f.WriteString(report.String())
	f.Close()
	fmt.Println("Created new suite", filename, "on", packageName)
}
