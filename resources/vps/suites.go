package vps

import (
	"systemintegrationtest/resources/core"
	_ "systemintegrationtest/resources/vps/suites"
)

func init() {
	core.AddResource("vps")
}
