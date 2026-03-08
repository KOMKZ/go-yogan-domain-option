package model

import (
	"testing"
)

func TestOption_TableName(t *testing.T) {
	o := Option{}
	if got := o.TableName(); got != "options" {
		t.Errorf("TableName() = %q, want options", got)
	}
}

func TestJSONValue_Scan_Nil(t *testing.T) {
	var j JSONValue
	if err := j.Scan(nil); err != nil {
		t.Fatalf("Scan(nil) err = %v", err)
	}
	if j != nil {
		t.Errorf("Scan(nil) j = %v, want nil", j)
	}
}

func TestJSONValue_Scan_Bytes(t *testing.T) {
	var j JSONValue
	if err := j.Scan([]byte(`{"key":"val"}`)); err != nil {
		t.Fatalf("Scan() err = %v", err)
	}
	if j["key"] != "val" {
		t.Errorf("j[key] = %v, want val", j["key"])
	}
}

func TestJSONValue_Scan_NonBytes(t *testing.T) {
	var j JSONValue
	if err := j.Scan(123); err != nil {
		t.Fatalf("Scan(int) err = %v", err)
	}
}

func TestJSONValue_Scan_InvalidJSON(t *testing.T) {
	var j JSONValue
	err := j.Scan([]byte(`{invalid`))
	if err == nil {
		t.Error("Scan(invalid json) should return error")
	}
}

func TestJSONValue_Value_Nil(t *testing.T) {
	var j JSONValue
	v, err := j.Value()
	if err != nil {
		t.Fatalf("Value() err = %v", err)
	}
	if v != nil {
		t.Errorf("Value() = %v, want nil", v)
	}
}

func TestJSONValue_Value_NonNil(t *testing.T) {
	j := JSONValue{"a": "b"}
	v, err := j.Value()
	if err != nil {
		t.Fatalf("Value() err = %v", err)
	}
	if v == nil {
		t.Fatal("Value() = nil, want non-nil")
	}
}

func TestJSONValue_String_Nil(t *testing.T) {
	var j JSONValue
	if got := j.String(); got != "" {
		t.Errorf("String() = %q, want empty", got)
	}
}

func TestJSONValue_String_NonNil(t *testing.T) {
	j := JSONValue{"x": float64(1)}
	s := j.String()
	if s == "" {
		t.Error("String() should not be empty")
	}
}
