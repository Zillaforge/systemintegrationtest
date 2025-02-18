package {{ .SuiteNameLower }}

import (
	_ "embed"
	coreSuite "systemintegrationtest/resources/core"
)

//go:embed README.md
var readme string

func init() {
	coreSuite.AddSuite("{{ .Resource }}", "{{ .SuiteNameLower }}", New{{ .SuiteNameUpperCamelCase }}())
}

type {{ .SuiteNameUpperCamelCase }} struct {
	coreSuite.BaseTestSuite
}

func New{{ .SuiteNameUpperCamelCase }}() coreSuite.Suite {
	s := &{{ .SuiteNameUpperCamelCase }}{}
	s.Resource = "{{ .Resource }}"
	s.Origin = s
	s.Readme = coreSuite.Readme(readme)
	return s
}
