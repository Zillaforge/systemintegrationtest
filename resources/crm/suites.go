package crm

import (
	"systemintegrationtest/resources/core"
	_ "systemintegrationtest/resources/crm/suites"
)

func init() {
	core.AddResource("crm")
}
