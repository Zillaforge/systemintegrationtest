package core

import (
	"strings"
)

type Readme string

func (r Readme) Title() string {
	args := strings.Split(r.String(), "\n")
	if len(args) > 0 {
		return args[0]
	}
	return ""
}

func (r Readme) String() string {
	return string(r)
}
