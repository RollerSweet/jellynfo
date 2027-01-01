package core

import (
	"slices"
	"time"
)

// Mark is one change in how a play went: the unix second, the second of the
// title it was at, and 1 when it played on from there or 0 when it stood still.
type Mark [3]int64

const (
	jump      = 15  // seconds off from where the picture should be: somebody skipped
	mostMarks = 500 // an app can flip between play and pause for ever
)

// note looks at how the play goes now and keeps it when that changed. moved
// tells that the app has just said a new place.
func (p *play) note(now time.Time, moved bool) {
	switch {
	case p.Paused:
		p.mark(now, false, moved)
	case p.Position > 0 && now.Sub(p.moved) > hung:
		p.mark(p.moved, false, true)
	default:
		p.mark(now, true, moved)
	}
}

func (p *play) mark(at time.Time, on, moved bool) {
	m := Mark{at.Unix(), int64(p.Position), 0}
	if on {
		m[2] = 1
	}
	if n := len(p.Marks); n > 0 {
		last := p.Marks[n-1]
		want := last[1]
		if last[2] == 1 {
			want += max(0, m[0]-last[0])
		}
		switch {
		case !moved && m[2] == last[2]:
			return
		case !moved: // the place the app told last is old by now
			m[1] = want
		case m[2] == last[2] && max(m[1]-want, want-m[1]) <= jump:
			return
		}
	}
	if len(p.Marks) >= mostMarks {
		return
	}
	if p.Runtime > 0 {
		m[1] = min(m[1], int64(p.Runtime))
	}
	p.Marks, p.dirty = append(p.Marks, m), true
}

func (p *play) marksJSON() any { return marksJSON(p.Marks) }

// The column holds a list, also when there is nothing in it.
func marksJSON(m []Mark) any { return mustJSON(append([]Mark{}, m...)) }

// stop closes the marks of a play that was over at this time.
func (p *play) stop(at time.Time) {
	n := len(p.Marks)
	for n > 0 && p.Marks[n-1][0] > at.Unix() {
		n--
	}
	p.Marks = slices.Clip(p.Marks[:n]) // a copy of the list may still be read
	p.mark(at, false, false)
}
