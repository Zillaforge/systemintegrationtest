package core

import (
	"fmt"
	"time"
)

type Action string

var (
	Start   Action = "start"
	Run     Action = "run"
	Pass    Action = "pass"
	Fail    Action = "fail"
	Output  Action = "output"
	Skip    Action = "skip"
	Error   Action = "error"
	Summary Action = "summary"
)

type VerboseLog struct {
	Time     time.Time `json:"Time"`
	CaseName string    `json:"caseName"`
	FuncName string    `json:"funcName"`
	Action   Action    `json:"action"`
	Output   string    `json:"output"`
	Elapsed  float64   `json:"Elapsed"`
}

func (s *BaseTestSuite) Verbose(a ...interface{}) {
	s.appendVerboseLog(VerboseLog{
		CaseName: s.testName,
		FuncName: s.funcName,
		Action:   Output,
		Output:   fmt.Sprintln(a...)})
}

func (s *BaseTestSuite) Verbosef(format string, a ...interface{}) {
	s.Verbose(fmt.Sprintf(format, a...))
}

func (s *BaseTestSuite) VerboseLog() []VerboseLog {
	return s.verboseLog
}

func (s *BaseTestSuite) appendVerboseLog(l VerboseLog) {
	l.Time = time.Now()
	if l.Elapsed < 0 {
		l.Elapsed = -1 * l.Elapsed
	}
	s.verboseLog = append(s.verboseLog, l)
}
