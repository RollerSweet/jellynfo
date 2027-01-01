package core

import (
	"reflect"
	"testing"
	"time"
)

// looks plays a film the way observe does: one look every few seconds.
func TestMarks(t *testing.T) {
	now := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	t0 := now.Unix()
	p := &play{start: now, seen: now, moved: now}
	p.Position = 100
	p.mark(now, true, true)
	look := func(after time.Duration, pos int, paused bool) {
		now = now.Add(after)
		if p.Paused != paused {
			p.Paused, p.moved = paused, now
		}
		moved := pos != p.Position
		if moved {
			p.move(pos, now)
		}
		p.note(now, moved)
	}
	look(10*time.Second, 110, false) // plays on
	look(3*time.Second, 110, false)  // the app has not told a new place yet
	look(7*time.Second, 120, false)
	want := []Mark{{t0, 100, 1}}
	if !reflect.DeepEqual(p.Marks, want) {
		t.Fatalf("while playing: %v", p.Marks)
	}
	look(10*time.Second, 130, true) // paused
	look(5*time.Minute, 130, true)
	look(3*time.Second, 130, false)  // goes on
	look(10*time.Second, 600, false) // skips ahead
	look(10*time.Second, 300, false) // and back
	want = append(want, Mark{t0 + 30, 130, 0}, Mark{t0 + 333, 130, 1}, Mark{t0 + 343, 600, 1}, Mark{t0 + 353, 300, 1})
	if !reflect.DeepEqual(p.Marks, want) {
		t.Fatalf("pause and skips: %v, want %v", p.Marks, want)
	}
}

// A pause is noted where the film was, also when the app had not said so yet.
func TestMarkPauseBetweenReports(t *testing.T) {
	now := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	p := &play{start: now, seen: now, moved: now}
	p.mark(now, true, true)
	p.Paused = true
	p.note(now.Add(8*time.Second), false)
	if got := p.Marks[len(p.Marks)-1]; got != (Mark{now.Unix() + 8, 8, 0}) {
		t.Errorf("%v", p.Marks)
	}
}

// A player that hangs stopped when the picture did, not five minutes later.
func TestMarkHung(t *testing.T) {
	now := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	p := &play{start: now, seen: now, moved: now}
	p.Position = 50
	p.mark(now, true, true)
	p.note(now.Add(hung+time.Second), false)
	if got := p.Marks[len(p.Marks)-1]; got != (Mark{now.Unix(), 50, 0}) {
		t.Errorf("%v", p.Marks)
	}
}

// The end of a play closes it, and nothing is left after the end.
func TestMarkEnd(t *testing.T) {
	p := &play{}
	p.Marks = []Mark{{1000, 0, 1}, {1100, 100, 0}, {1200, 100, 1}}
	p.stop(time.Unix(1150, 0))
	if want := []Mark{{1000, 0, 1}, {1100, 100, 0}}; !reflect.DeepEqual(p.Marks, want) {
		t.Errorf("%v", p.Marks)
	}
	p.Marks = []Mark{{1000, 0, 1}}
	p.stop(time.Unix(1060, 0))
	if want := []Mark{{1000, 0, 1}, {1060, 60, 0}}; !reflect.DeepEqual(p.Marks, want) {
		t.Errorf("%v", p.Marks)
	}
}
