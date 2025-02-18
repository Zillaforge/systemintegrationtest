package mts

import (
	"systemintegrationtest/resources/core"
	_ "systemintegrationtest/resources/mts/suites"
)

func init() {
	core.AddResource("mts")
}
