package core

import (
	"fmt"
	"reflect"
	"regexp"
)

type reflectInf struct {
	methodFinder reflect.Type
	setupFunc    *reflect.Method
	beforeFunc   *reflect.Method
	afterFunc    *reflect.Method
	sitFunc      []reflect.Method
}

func methodFilter(testName, regex, name string) (bool, error) {
	if ok, _ := regexp.MatchString(regex, name); !ok {
		return false, nil
	}
	return regexp.MatchString("", name)
}

func (r *reflectInf) prepare(i interface{}) string {
	r.clean()
	r.methodFinder = reflect.TypeOf(i)
	testName := r.methodFinder.Elem().Name()
	for index := 0; index < r.methodFinder.NumMethod(); index++ {
		method := r.methodFinder.Method(index)
		if ok, _ := methodFilter(testName, fmt.Sprintf("^Setup%s", testName), method.Name); ok {
			r.setupFunc = &method
		}
		if ok, _ := methodFilter(testName, fmt.Sprintf("^Before%s", testName), method.Name); ok {
			r.beforeFunc = &method
		}
		if ok, _ := methodFilter(testName, fmt.Sprintf("^After%s", testName), method.Name); ok {
			r.afterFunc = &method
		}

		if ok, _ := methodFilter(testName, "^SIT[0-9]{2}", method.Name); ok {
			r.sitFunc = append(r.sitFunc, method)
		}
	}
	return testName
}

func (r *reflectInf) clean() {
	r.afterFunc = nil
	r.methodFinder = nil
	r.setupFunc = nil
	r.beforeFunc = nil
	r.sitFunc = nil
}
