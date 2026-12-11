package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// Every lane's tiles and total must start in the same column, whether its name
// is short, exactly laneNameMax long, or truncated with "…".
func TestRenderLanesAlignsTruncatedNames(t *testing.T) {
	weeks := windowWeeks(date(2026, time.September, 6), date(2026, time.November, 28))
	long := strings.Repeat("x", laneNameMax)
	lanes := []repoLane{
		{name: "assetblocks/paperclip-integration", weeks: make([]int, len(weeks)), total: 2},
		{name: "dots", weeks: make([]int, len(weeks)), total: 632},
		{name: long, weeks: make([]int, len(weeks)), total: 1},
	}
	for i := range lanes {
		lanes[i].weeks[len(weeks)-1] = lanes[i].total
	}
	cfg := config{username: "someone", label: "last 12 weeks", to: date(2026, time.November, 28), nRepos: 3}

	var buf bytes.Buffer
	renderLanes(&buf, cfg, weeks, lanes)

	names := []string{truncate(lanes[0].name, laneNameMax), "dots", long}
	if utf8.RuneCountInString(names[0]) != laneNameMax || !strings.HasSuffix(names[0], "…") {
		t.Fatalf("truncate gave %q, want %d runes ending in …", names[0], laneNameMax)
	}
	var tileCol, endCol []int
	for _, line := range strings.Split(buf.String(), "\n") {
		for _, n := range names {
			if !strings.HasPrefix(line, "  "+n+" ") {
				continue
			}
			rest := strings.TrimPrefix(line, "  "+n)
			tileCol = append(tileCol, 2+utf8.RuneCountInString(n)+len(rest)-len(strings.TrimLeft(rest, " ")))
			endCol = append(endCol, utf8.RuneCountInString(line))
		}
	}
	if len(tileCol) != len(names) {
		t.Fatalf("found %d lane rows, want %d:\n%s", len(tileCol), len(names), buf.String())
	}
	for i := range names {
		if tileCol[i] != 2+laneNameMax+2 || endCol[i] != endCol[0] {
			t.Errorf("lane %q: tiles at column %d (want %d), row ends at %d (want %d)\n%s",
				names[i], tileCol[i], 2+laneNameMax+2, endCol[i], endCol[0], buf.String())
		}
	}
}
