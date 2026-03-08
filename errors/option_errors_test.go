package errors

import (
	"testing"
)

func TestErrors_NotNil(t *testing.T) {
	if ErrOptionNotFound == nil {
		t.Error("ErrOptionNotFound should not be nil")
	}
	if ErrKeyExists == nil {
		t.Error("ErrKeyExists should not be nil")
	}
}

func TestErrors_Messages(t *testing.T) {
	if ErrOptionNotFound.Error() != "option not found" {
		t.Errorf("ErrOptionNotFound = %q", ErrOptionNotFound.Error())
	}
	if ErrKeyExists.Error() != "option key already exists" {
		t.Errorf("ErrKeyExists = %q", ErrKeyExists.Error())
	}
}

func TestErrors_Distinct(t *testing.T) {
	if ErrOptionNotFound == ErrKeyExists {
		t.Error("errors should be distinct")
	}
}
