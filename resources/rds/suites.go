package rds

import (
	"systemintegrationtest/resources/core"
	_ "systemintegrationtest/resources/rds/suites"
)

func init() {
	core.AddResource("rds")
}
