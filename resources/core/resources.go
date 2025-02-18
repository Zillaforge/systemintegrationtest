package core

import (
	"fmt"
	"os"
)

var (
	Resources ResourcesMapType = ResourcesMapType{}
)

func AddSuite(resourceName, suiteName string, s Suite) {
	if _, ok := Resources.Get(resourceName); !ok {
		Resources[resourceName] = SuiteMapType{}
	}

	suites, _ := Resources.Get(resourceName)

	if _, ok := suites.Get(suiteName); ok {
		fmt.Printf("initialize suite conflict (%s/%s)", resourceName, suiteName)
		os.Exit(2)
	}

	suites[suiteName] = s
}

func AddResource(resourceName string) {
	if _, ok := Resources.Get(resourceName); !ok {
		Resources[resourceName] = SuiteMapType{}
	}
}
