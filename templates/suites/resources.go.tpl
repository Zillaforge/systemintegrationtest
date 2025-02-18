package {{ .PackageName }}
{{ $length := len .Imports }}{{ if ne $length 0 }}
import (
	_ "systemintegrationtest/resources/suites"
)
{{ end }}