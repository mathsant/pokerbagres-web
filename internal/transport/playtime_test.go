package transport

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/mathsant/pokerbagres-web/internal/table"
)

func TestPlayTimeAndHandsWonOnTheWire(t *testing.T) {
	view := func(p table.PlayTime, won int) string {
		b, err := json.Marshal(toTableState(table.TableView{
			Table:      table.TableInfo{PlayTime: p},
			Scoreboard: []table.ScoreRow{{Nickname: "Ana", HandsWon: won}},
			Tournament: &table.TournamentView{Standings: []table.Standing{{Nickname: "Ana", HandsWon: won}}},
		}))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	got := view(table.PlayTime{Counted: true, Elapsed: 90 * time.Second, Running: true}, 0)
	if !strings.Contains(got, `"playTimeMs":90000,"playTimeRunning":true`) || strings.Count(got, `"handsWon":0`) != 2 {
		t.Errorf("counted: %s", got)
	}
	got = view(table.PlayTime{}, table.NotCounted)
	if !strings.Contains(got, `"playTimeMs":null,"playTimeRunning":false`) || strings.Contains(got, "handsWon") {
		t.Errorf("not counted: %s", got)
	}
}
