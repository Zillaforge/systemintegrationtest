package main

import (
	"systemintegrationtest/cmd"
	_ "systemintegrationtest/configs"
	_ "systemintegrationtest/resources"
)

func main() {
	cmd.Execute()
}
