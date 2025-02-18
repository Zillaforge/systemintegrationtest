package rss

import (
	"systemintegrationtest/resources/core"
	_ "systemintegrationtest/resources/rss/suites"
)

func init() {
	core.AddResource("rss")
}
