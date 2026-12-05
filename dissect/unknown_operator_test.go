package dissect

import (
	"encoding/json"
	"testing"
)

// an operator ID no build knows about, like a new season's operator
const unknownOp Operator = 999999999999

func TestUnknownOperatorDoesNotPanic(t *testing.T) {
	if _, ok := unknownOp.LookupRole(); ok {
		t.Fatal("LookupRole reported a role for an unknown operator")
	}
	if got, want := unknownOp.Name(), "Unknown(999999999999)"; got != want {
		t.Fatalf("Name() = %q, want %q", got, want)
	}
	b, err := json.Marshal(unknownOp)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(b), `{"name":"Unknown(999999999999)","id":999999999999}`; got != want {
		t.Fatalf("json = %s, want %s", got, want)
	}
	b, _ = json.Marshal(Map(123))
	if got, want := string(b), `{"name":"Unknown(123)","id":123}`; got != want {
		t.Fatalf("map json = %s, want %s", got, want)
	}
	if got := Ace.Name(); got != "Ace" {
		t.Fatalf("Ace.Name() = %q", got)
	}
}

func TestY11S3Operators(t *testing.T) {
	// issue #130: 444310693746 panicked on Y11S3 replays
	if r, ok := SolidSnake.LookupRole(); !ok || r != Attack {
		t.Fatalf("SolidSnake role = %q, %v", r, ok)
	}
	if r, ok := Noor.LookupRole(); !ok || r != Defense {
		t.Fatalf("Noor role = %q, %v", r, ok)
	}
}

func TestDeriveTeamRolesSkipsUnknownOperators(t *testing.T) {
	r := &Reader{}
	r.Header.Players = []Player{
		{Username: "new", TeamIndex: 0, Operator: unknownOp},
		{Username: "def", TeamIndex: 1, Operator: Mute},
	}
	r.deriveTeamRoles() // must not panic
	if r.Header.Teams[1].Role != Defense || r.Header.Teams[0].Role != Attack {
		t.Fatalf("roles = %q / %q, want Attack / Defense", r.Header.Teams[0].Role, r.Header.Teams[1].Role)
	}
}

func TestPlayerStatsWithoutScoreboard(t *testing.T) {
	// seen on Y10S2 Test Server replays: players, but no scoreboard entries
	hs := true
	r := &Reader{}
	r.Header.Players = []Player{{Username: "a", Operator: Ace}, {Username: "b", TeamIndex: 1, Operator: Mute}}
	r.MatchFeedback = []MatchUpdate{
		{Type: Kill, Username: "a", Target: "b", Headshot: &hs},
		{Type: Kill, Username: "ghost", Target: "nobody"}, // not in the player list, no headshot flag
	}
	stats := r.PlayerStats() // must not panic
	if len(stats) != 2 || stats[0].Kills != 1 || !stats[1].Died {
		t.Fatalf("stats = %+v", stats)
	}
}
