package controller

import (
	"errors"
	"fmt"
	"systemintegrationtest/resources/core"
	"time"

	"go.uber.org/zap"
)

type RunResourceInput struct {
	Resource string
	Suite    string
	Regexp   string
}

type RunResourceOutput struct {
	Readme         core.Readme
	Verbose        []core.VerboseLog
	LastVerboseLog core.VerboseLog
	StartTime      time.Time
	EndTime        time.Time
}

func RunResource(in *RunResourceInput) (out *RunResourceOutput, err error) {
	cases, ok := core.Resources.Get(in.Resource)
	if !ok {
		errStr := fmt.Sprintf("can't find %s resource", in.Resource)
		zap.L().With(zap.Any("input", in)).Error(errStr)
		return nil, errors.New(errStr)
	}
	suite, ok := cases.Get(in.Suite)
	if !ok {
		errStr := fmt.Sprintf("can't find %s suite", in.Suite)
		zap.L().With(zap.Any("input", in)).Error(errStr)
		return nil, errors.New(errStr)
	}
	suite.SetupTest()
	suite.BeforeTest()
	startTime := time.Now()
	suite.RunSIT(in.Regexp)
	endTime := time.Now()
	suite.AfterTest()
	out = &RunResourceOutput{
		Readme:         suite.GetReadme(),
		Verbose:        suite.VerboseLog(),
		LastVerboseLog: suite.LastVerboseLog(),
		StartTime:      startTime,
		EndTime:        endTime,
	}

	return
}
