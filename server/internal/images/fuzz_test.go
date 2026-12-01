package images

import "testing"

// FuzzCanonicalSVG: the #216 gate (#324). What CanonicalSVG returns passes
// CheckSVG and is a fixed point.
func FuzzCanonicalSVG(f *testing.F) {
	f.Add([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0L10 10" fill="#000"/></svg>`))
	f.Add([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script><a href="javascript:x"><rect/></a></svg>`))
	f.Add([]byte(`<?xml version="1.0"?><!DOCTYPE svg [<!ENTITY x "y">]><svg xmlns="http://www.w3.org/2000/svg">&x;</svg>`))
	f.Fuzz(func(t *testing.T, data []byte) {
		CheckSVG(data)
		out, err := CanonicalSVG(data)
		if err != nil {
			return
		}
		if err := CheckSVG(out); err != nil {
			t.Fatalf("canonical SVG fails the check: %v\n%s", err, out)
		}
		again, err := CanonicalSVG(out)
		if err != nil || string(again) != string(out) {
			t.Fatalf("not a fixed point: %v\n%s\n%s", err, out, again)
		}
	})
}
