// Licensed under the MIT license, see LICENSE file for details.

package qt_test

import (
	"strings"
	"testing"
	"time"

	"github.com/go-quicktest/qt"
)

type sequence int

func (s sequence) Before(other sequence) bool { return s < other }

func TestBeforeAndAfter(t *testing.T) {
	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	stop := start.Add(time.Second)
	qt.Assert(t, qt.Before(start, stop))
	qt.Assert(t, qt.After(stop, start))
	qt.Assert(t, qt.Not(qt.Before(stop, start)))
	qt.Assert(t, qt.Not(qt.After(start, stop)))
	qt.Assert(t, qt.Before(sequence(1), sequence(2)))

	same := start.In(time.FixedZone("test", 3600))
	qt.Assert(t, qt.Not(qt.Before(start, same)))
	qt.Assert(t, qt.Not(qt.After(start, same)))

	for _, tt := range []struct {
		name    string
		checker qt.Checker
		message string
	}{
		{"before", qt.Before(stop, start), "got is not before want"},
		{"after", qt.After(start, stop), "got is not after want"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.checker.Check(nil); err == nil || !strings.Contains(err.Error(), tt.message) {
				t.Fatalf("expected %q, got %v", tt.message, err)
			}
			for i, arg := range tt.checker.Args() {
				name := []string{"got", "want"}[i]
				if arg.Name != name {
					t.Fatalf("argument %d: got %q, want %q", i, arg.Name, name)
				}
				if _, ok := arg.Value.(time.Time); !ok {
					t.Fatalf("argument %q: got %T, want time.Time", name, arg.Value)
				}
			}
		})
	}
}
