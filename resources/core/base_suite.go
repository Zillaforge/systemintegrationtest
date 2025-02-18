package core

import (
	"reflect"
	_ "systemintegrationtest/configs"
	"time"
)

// BaseTestSuite ...
type BaseTestSuite struct {
	reflectInf
	Origin   interface{}
	Readme   Readme
	Resource string
	// FallThrough 是否要忽視當前SIT錯誤且要完成所有SIT，預設值為false
	FallThrough bool
	Skip        bool

	testName       string
	funcName       string
	interrupt      bool
	verboseLog     []VerboseLog
	lastVerboseLog VerboseLog
	now            time.Time
	sitPassAction  bool
}

func (s *BaseTestSuite) SetupTest() {
	s.now = time.Now()
	s.testName = s.prepare(s.Origin)
	s.appendVerboseLog(VerboseLog{
		CaseName: s.testName,
		Action:   Start,
		Output:   s.Readme.Title()})
	if s.setupFunc != nil {
		now := time.Now()
		{
			s.funcName = s.setupFunc.Name
			s.setupFunc.Func.Call([]reflect.Value{reflect.ValueOf(s.Origin)})
		}
		s.appendVerboseLog(VerboseLog{
			CaseName: s.testName,
			FuncName: s.funcName,
			Action:   Run,
			Elapsed:  float64(time.Until(now).Milliseconds())})
	}
}

// BeforeTest ....
func (s *BaseTestSuite) BeforeTest() {
	if s.beforeFunc != nil {
		now := time.Now()
		{
			s.funcName = s.beforeFunc.Name
			s.beforeFunc.Func.Call([]reflect.Value{reflect.ValueOf(s.Origin)})
		}
		s.appendVerboseLog(VerboseLog{
			CaseName: s.testName,
			FuncName: s.funcName,
			Action:   Run,
			Elapsed:  float64(time.Until(now).Milliseconds())})
	}
}

// AfterTest ....
func (s *BaseTestSuite) AfterTest() {
	if s.afterFunc != nil {
		now := time.Now()
		{
			s.funcName = s.afterFunc.Name
			s.afterFunc.Func.Call([]reflect.Value{reflect.ValueOf(s.Origin)})
		}
		s.appendVerboseLog(VerboseLog{
			CaseName: s.testName,
			FuncName: s.funcName,
			Action:   Run,
			Elapsed:  float64(time.Until(now).Milliseconds())})
	}
	s.end()
}

func (s *BaseTestSuite) RunSIT(regexp string) {
	s.sitPassAction = true
	for _, f := range s.sitFunc {
		// fmt.Printf("the function processing %v\n", f)
		s.funcName = f.Name
		isRegexpMatch := func() bool {
			if regexp == "" {
				return true
			}
			return matchRegexp(regexp, s.funcName)
		}()
		// 略過測試
		if s.Skip {
			s.appendVerboseLog(VerboseLog{
				CaseName: s.testName,
				FuncName: "ALL SIT",
				Action:   Skip})
			return
		}
		if !s.interrupt && isRegexpMatch {
			now := time.Now()
			{
				f.Func.Call([]reflect.Value{reflect.ValueOf(s.Origin)})
			}
			s.appendVerboseLog(VerboseLog{
				CaseName: s.testName,
				FuncName: s.funcName,
				Action: func() Action {
					if !s.sitPassAction {
						return Fail
					}
					return Pass
				}(),
				Output: func() string {
					if !s.sitPassAction {
						return string(Fail)
					}
					return string(Pass)
				}(),
				Elapsed: float64(time.Until(now).Milliseconds())})
		} else {
			s.appendVerboseLog(VerboseLog{
				CaseName: s.testName,
				FuncName: s.funcName,
				Action:   Skip})
		}
	}
}

func (s *BaseTestSuite) end() {
	vlog := VerboseLog{
		CaseName: s.testName,
		FuncName: "",
		Action:   Summary,
		Output: func() string {
			if !s.sitPassAction {
				return string(Fail)
			} else if s.Skip {
				return string(Skip)
			}
			return string(Pass)
		}(),
		Elapsed: float64(time.Until(s.now).Milliseconds())}
	s.appendVerboseLog(vlog)
	s.lastVerboseLog = vlog
}

func (s *BaseTestSuite) LastVerboseLog() VerboseLog {
	return s.lastVerboseLog
}

func (s *BaseTestSuite) GetReadme() Readme {
	return s.Readme
}

func (s *BaseTestSuite) ResourceName() string {
	return s.Resource
}

func (s *BaseTestSuite) SuiteName() string {
	return s.prepare(s.Origin)
}
