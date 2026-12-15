package testplatform

import (
	"runtime"
	"testing"
)

func Require(t *testing.T, directory string) {
	t.Helper()
	rules, err := New()
	if err != nil {
		t.Fatal(err)
	}
	decision, err := rules.GetDecision(runtime.GOOS+"/"+runtime.GOARCH, Test{Package: directory, Name: t.Name()})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Exclusion != "" {
		t.Skip("platform exclusion: " + decision.Exclusion)
	}
}
