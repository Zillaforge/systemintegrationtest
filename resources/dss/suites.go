package dss

import (
	"systemintegrationtest/resources/core"
	_ "systemintegrationtest/resources/dss/suites"
)

func init() {
	core.AddResource("dss")
}
