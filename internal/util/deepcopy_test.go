package util

import "testing"

type testStruct struct { A int; B string }

func TestDeepCopy(t *testing.T) {
	src := testStruct{A:1, B:"x"}
	dst, err := DeepCopy(src)
	if err != nil { t.Fatal(err) }
	if dst.A != 1 || dst.B != "x" { t.Fatal("copy mismatch") }
	dst.A = 2
	if src.A != 1 { t.Fatal("deep copy failed") }
}
