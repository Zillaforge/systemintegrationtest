package drs

import (
	"systemintegrationtest/resources/core"
	_ "systemintegrationtest/resources/drs/suites"
)

func init() {
	core.AddResource("drs")
}
