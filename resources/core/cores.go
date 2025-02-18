package core

import "sort"

const (
	_All = "*"
)

type Suite interface {
	SetupTest()
	BeforeTest()
	AfterTest()
	RunSIT(regexp string)
	VerboseLog() []VerboseLog
	LastVerboseLog() VerboseLog
	GetReadme() Readme
	ResourceName() string
	SuiteName() string
}

type SuiteMapType map[string]Suite

func (s SuiteMapType) Get(key string) (c Suite, ok bool) {
	c, ok = s[key]
	return
}

func (s SuiteMapType) GetSuites(args []string) (suitesName []string) {
	isAll := func() bool {
		for _, suite := range args {
			if suite == _All {
				return true
			}
		}
		return false
	}()

	if isAll {
		for k := range s {
			suitesName = append(suitesName, k)
		}
		return suitesName
	}

	for _, arg := range args {
		if _, ok := s.Get(arg); ok {
			suitesName = append(suitesName, arg)
		}
	}
	return suitesName
}

func (s SuiteMapType) Keys() (keys []string) {
	keys = make([]string, 0, len(s))
	for k := range s {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return
}

type ResourcesMapType map[string]SuiteMapType

func (r ResourcesMapType) Get(key string) (c SuiteMapType, ok bool) {
	c, ok = r[key]
	return
}

func (r ResourcesMapType) GetResources(args []string) (resName []string) {
	isAll := func() bool {
		for _, res := range args {
			if res == _All {
				return true
			}
		}
		return false
	}()

	if isAll {
		for k := range r {
			resName = append(resName, k)
		}
		return resName
	}

	for _, arg := range args {
		if _, ok := r.Get(arg); ok {
			resName = append(resName, arg)
		}
	}
	return resName
}

func (s ResourcesMapType) Keys() (keys []string) {
	keys = make([]string, 0, len(s))
	for k := range s {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return
}
