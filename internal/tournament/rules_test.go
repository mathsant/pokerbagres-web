package tournament

import (
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestLevelsAndBlinds(t *testing.T) {
	s := DefaultConfig().Structure
	tests := []struct {
		elapsed time.Duration
		level   int
		left    time.Duration
		blinds  BlindLevel
	}{
		{0, 0, 5 * time.Minute, BlindLevel{10, 20}},
		{5*time.Minute - 1, 0, 1, BlindLevel{10, 20}},
		{5 * time.Minute, 1, 5 * time.Minute, BlindLevel{15, 30}},
		{37 * time.Minute, 7, 3 * time.Minute, BlindLevel{200, 400}},
		{40 * time.Minute, 8, 5 * time.Minute, BlindLevel{400, 800}},
		{46 * time.Minute, 9, 4 * time.Minute, BlindLevel{800, 1600}},
	}
	for _, tt := range tests {
		level, left := s.Level(tt.elapsed)
		if level != tt.level || left != tt.left || s.Blinds(level) != tt.blinds {
			t.Errorf("%s: level %d, left %s, blinds %v", tt.elapsed, level, left, s.Blinds(level))
		}
	}
	if b := s.Blinds(100000); b.Small <= 0 || b.Small > b.Big {
		t.Errorf("blinds overflow: %v", b)
	}
}

func TestPrizes(t *testing.T) {
	s := DefaultConfig().Structure
	tests := []struct {
		buyIn   int64
		players int
		want    []int64
	}{
		{500, 2, []int64{1000}},
		{1000, 3, []int64{3000}},
		{1000, 4, []int64{2600, 1400}},
		{1000, 5, []int64{3250, 1750}},
		{1000, 6, []int64{3000, 1800, 1200}},
		{5000, 6, []int64{15000, 9000, 6000}},
		{7, 6, []int64{22, 12, 8}}, // 42: 21, 12.6 and 8.4
	}
	for _, tt := range tests {
		if got := s.PrizesFor(tt.buyIn, tt.players); !slices.Equal(got, tt.want) {
			t.Errorf("%d x %d: %v, want %v", tt.buyIn, tt.players, got, tt.want)
		}
	}
	for players := 2; players <= 6; players++ {
		for buyIn := int64(1); buyIn < 1000; buyIn++ {
			var sum int64
			for _, p := range s.PrizesFor(buyIn, players) {
				sum += p
			}
			if sum != buyIn*int64(players) {
				t.Fatalf("%d x %d: prizes add up to %d", buyIn, players, sum)
			}
		}
	}
}

func TestPlaces(t *testing.T) {
	six := []int64{3000, 1800, 1200}
	tests := []struct {
		name   string
		out    []Stake
		ahead  int
		prizes []int64
		dealer int
		want   []Place
	}{
		{"one out", []Stake{{3, 100}}, 5, six, 0, []Place{{3, 6, 0}}},
		{"more chips is higher", []Stake{{1, 100}, {2, 300}}, 1, six, 0, []Place{{2, 2, 1800}, {1, 3, 1200}}},
		{"tie shares two prizes", []Stake{{1, 200}, {2, 200}}, 1, six, 0, []Place{{1, 2, 1500}, {2, 2, 1500}}},
		{"tie over the last prize", []Stake{{1, 200}, {2, 200}}, 2, six, 0, []Place{{1, 3, 600}, {2, 3, 600}}},
		{"tie with no prize", []Stake{{1, 200}, {2, 200}}, 3, six, 0, []Place{{1, 4, 0}, {2, 4, 0}}},
		{"odd chip left of the dealer", []Stake{{0, 200}, {5, 200}}, 1, []int64{10, 4, 3}, 4, []Place{{5, 2, 4}, {0, 2, 3}}},
		{"odd chip past the last seat", []Stake{{1, 200}, {5, 200}}, 1, []int64{10, 4, 3}, 5, []Place{{1, 2, 4}, {5, 2, 3}}},
		{"tie and one behind", []Stake{{1, 200}, {2, 100}, {3, 200}}, 1, six, 0, []Place{{1, 2, 1500}, {3, 2, 1500}, {2, 4, 0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Places(tt.out, tt.ahead, tt.prizes, tt.dealer, 6); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestShareUnpaid(t *testing.T) {
	tests := []struct {
		name  string
		total int64
		in    []Stake
		want  map[int]int64
	}{
		{"even", 6000, []Stake{{0, 1500}, {1, 1500}}, map[int]int64{0: 3000, 1: 3000}},
		{"odd to most chips", 100, []Stake{{0, 1000}, {1, 3000}, {2, 500}}, map[int]int64{0: 33, 1: 34, 2: 33}},
		{"tied, left of the dealer", 101, []Stake{{0, 1000}, {3, 1000}}, map[int]int64{0: 50, 3: 51}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ShareUnpaid(tt.total, tt.in, 2, 6); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfigValidate(t *testing.T) {
	if err := DefaultConfig().Validate(); err != nil {
		t.Fatal(err)
	}
	if DefaultConfig().Enabled {
		t.Error("on by default")
	}
	tests := []struct {
		name   string
		change func(c *Config)
	}{
		{"empty menu", func(c *Config) { c.Menu = nil }},
		{"free entry", func(c *Config) { c.Menu[0].BuyIn = 0 }},
		{"one seat", func(c *Config) { c.Menu[0].Seats = 1 }},
		{"seven seats", func(c *Config) { c.Menu[0].Seats = 7 }},
		{"repeated", func(c *Config) { c.Menu[1] = c.Menu[0] }},
		{"no prizes for the seats", func(c *Config) { delete(c.Prizes, 2) }},
		{"prizes under 100", func(c *Config) { c.Prizes[6] = []int64{50, 30} }},
		{"second above first", func(c *Config) { c.Prizes[4] = []int64{40, 60} }},
		{"more prizes than players", func(c *Config) { c.Prizes[2] = []int64{40, 30, 30} }},
		{"no levels", func(c *Config) { c.Levels = nil }},
		{"blinds go down", func(c *Config) { c.Levels[1] = BlindLevel{5, 10} }},
		{"no stack", func(c *Config) { c.StartingStack = 0 }},
		{"no level time", func(c *Config) { c.LevelTime = 0 }},
		{"no grace", func(c *Config) { c.QueueGrace = 0 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := DefaultConfig()
			tt.change(&c)
			if c.Validate() == nil {
				t.Error("accepted")
			}
		})
	}
}
