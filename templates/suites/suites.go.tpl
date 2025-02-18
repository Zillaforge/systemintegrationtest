package {{ .PackageName }}

import (
	"systemintegrationtest/resources/core"
{{- $length := len .Imports }}{{- if ne $length 0 }}
	_ "systemintegrationtest/resources/{{ .PackageName }}/{{ .InitFolder }}"
{{- end }}
)

func init() {
	core.AddResource("{{- .PackageName }}")
}
