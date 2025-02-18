package des

import (
	"systemintegrationtest/resources/core"
	_ "systemintegrationtest/resources/des/suites"
)

func init() {
	core.AddResource("des")
}
