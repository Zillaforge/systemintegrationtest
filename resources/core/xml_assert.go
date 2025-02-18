package core

import (
	"errors"
	"fmt"

	"github.com/ajankovic/xdiff"
	"github.com/ajankovic/xdiff/parser"
)

const PRESENCE = "[[PRESENCE]]"

type xmlAssert interface {
	Fail(failureMessage string, msgAndArgs ...interface{}) bool
}
type XMLAssert struct {
	tt xmlAssert
}

func NewXMLAssert(t xmlAssert) *XMLAssert {
	return &XMLAssert{tt: t}
}

func (xml *XMLAssert) Assertf(actualXMLStr string, expectedXMLStr string) {
	p := parser.New()
	actualXML, err := p.ParseBytes([]byte(actualXMLStr))
	if err != nil {

		xml.tt.Fail("actual is not XML format")
		return
	}
	expectedXML, err := p.ParseBytes([]byte(expectedXMLStr))
	if err != nil {
		xml.tt.Fail("expected is not XML format")
		return
	}

	diff, err := xdiff.Compare(actualXML, expectedXML)
	if err != nil {
		xml.tt.Fail("XML compare failed", err.Error())
		return
	}
	if err := xml.encode(diff); err != nil {
		xml.tt.Fail("get diff", err.Error())
		return
	}
}

func (xml *XMLAssert) encode(deltas []xdiff.Delta) error {
	if len(deltas) == 0 {
		return nil
	}
	for _, d := range deltas {
		if (d.Operation == xdiff.Update) &&
			(string(d.Object.Value) == PRESENCE || string(d.Subject.Value) == PRESENCE) {
			continue
		}
		if (d.Operation == xdiff.Insert) &&
			(string(d.Subject.Value) == PRESENCE) {
			return fmt.Errorf(fmt.Sprintf("%s need value", string(d.Subject.Signature)))
		}
		return errors.New(fmt.Sprintln(d.Operation, d.Subject, d.Object))
	}
	return nil
}
