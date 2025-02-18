package ats

import (
	"systemintegrationtest/resources/core"
	_ "systemintegrationtest/resources/ats/suites"
)

func init() {
	core.AddResource("ats")
}
