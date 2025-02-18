package tks

import (
	_ "systemintegrationtest/resources/cks/suites"
	"systemintegrationtest/resources/core"
)

func init() {
	core.AddResource("cks")
}
