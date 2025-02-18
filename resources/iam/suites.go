package iam

import (
	"systemintegrationtest/resources/core"
	_ "systemintegrationtest/resources/iam/suites"
)

func init() {
	core.AddResource("iam")
}
