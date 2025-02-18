package vrm

import (
	"systemintegrationtest/resources/core"
	_ "systemintegrationtest/resources/vrm/suites"
)

func init() {
	core.AddResource("vrm")
}
