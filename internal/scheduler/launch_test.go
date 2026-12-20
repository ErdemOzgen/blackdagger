package scheduler

import (
	"github.com/ErdemOzgen/blackdagger/internal/test"
	"testing"
	"time"
)

func TestK15WallTime(t *testing.T) {
	zone, e := time.LoadLocation("Europe/Brussels")
	if e != nil {
		t.Fatal(e)
	}
	s := Scheduler{logger: test.NewLogger()}
	spring := time.Date(2026, 3, 29, 1, 59, 0, 0, zone)
	if s.nextTick(spring).Hour() != 3 {
		t.Fatal("clock gap")
	}
	autumn := time.Date(2026, 10, 25, 0, 30, 0, 0, time.UTC).In(zone)
	g := &s.launches
	if g.begin("one", autumn) != "" || g.begin("one", autumn) != "ACTIVE" {
		t.Fatal("duplicate launch")
	}
	g.finish("one")
	if g.begin("one", autumn.Add(time.Hour)) != "DUPLICATE_LOCAL_MINUTE" {
		t.Fatal("clock fold")
	}
}
