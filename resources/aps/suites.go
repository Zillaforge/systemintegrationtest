package iam

import (
	_ "systemintegrationtest/resources/aps/suites"
	"systemintegrationtest/resources/core"
)

func init() {
	core.AddResource("aps")
}
