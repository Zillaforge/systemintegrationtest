package {{ .PackageName }}
{{ $length := len .Imports }}{{ if ne $length 0 }}
import (
    {{- range $import := .Imports }}
	_ "{{ $import }}"
    {{- end }}
)
{{ end }}