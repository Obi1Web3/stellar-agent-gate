package gate

import "testing"

func TestNullifierScoping(t *testing.T) {
a := ComputeNullifier("seed-1", "orbit-26")
b := ComputeNullifier("seed-1", "orbit-26")
c := ComputeNullifier("seed-1", "other-scope")
if a != b || a == c || len(a) != 64 {
t.Fatalf("unexpected nullifier behavior: a=%s c=%s", a, c)
}
}
