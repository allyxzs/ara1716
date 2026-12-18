package main

import (
	"fmt"
	"math"
	"sort"
)

// Yoga core: pose library by category/level/focus, sequence builder that
// always warms up and cools down, fills the requested duration with main
// poses favouring the focus, and paces holds by breath (1 breath = 8s).
// Local only, standard library only.

type Input struct {
	DurationMin float64 `json:"duration_min"`
	Level       int     `json:"level"`
	Focus       string  `json:"focus"` // strength|flexibility|balance|calm
}

type Pose struct {
	Key      string
	Category string
	MinLevel int
	Focus    string
	HoldSec  int
}

type Report struct {
	Poses     []Pose
	TotalSec  int
	Breaths   int
	Intensity float64 // 0-10
	Focus     string
	Level     int
}

var warmup = []Pose{{Key: "easy_breath", Category: "breath"}, {Key: "cat_cow", Category: "mobility"}}
var cooldown = []Pose{{Key: "supine_twist", Category: "twist"}, {Key: "savasana", Category: "rest"}}

var library = []Pose{
	{Key: "mountain", Category: "standing", MinLevel: 1, Focus: "calm"},
	{Key: "warrior2", Category: "standing", MinLevel: 1, Focus: "strength"},
	{Key: "chair", Category: "standing", MinLevel: 2, Focus: "strength"},
	{Key: "triangle", Category: "standing", MinLevel: 1, Focus: "flexibility"},
	{Key: "tree", Category: "balance", MinLevel: 1, Focus: "balance"},
	{Key: "eagle", Category: "balance", MinLevel: 2, Focus: "balance"},
	{Key: "dancer", Category: "balance", MinLevel: 3, Focus: "balance"},
	{Key: "half_moon", Category: "balance", MinLevel: 2, Focus: "balance"},
	{Key: "crow", Category: "balance", MinLevel: 3, Focus: "strength"},
	{Key: "plank", Category: "core", MinLevel: 1, Focus: "strength"},
	{Key: "side_plank", Category: "core", MinLevel: 2, Focus: "strength"},
	{Key: "boat", Category: "core", MinLevel: 2, Focus: "strength"},
	{Key: "bridge", Category: "backbend", MinLevel: 1, Focus: "strength"},
	{Key: "cobra", Category: "backbend", MinLevel: 1, Focus: "flexibility"},
	{Key: "locust", Category: "backbend", MinLevel: 2, Focus: "strength"},
	{Key: "wheel", Category: "backbend", MinLevel: 3, Focus: "flexibility"},
	{Key: "pigeon", Category: "hip", MinLevel: 2, Focus: "flexibility"},
	{Key: "lizard", Category: "hip", MinLevel: 2, Focus: "flexibility"},
	{Key: "happy_baby", Category: "hip", MinLevel: 1, Focus: "calm"},
	{Key: "legs_up_wall", Category: "hip", MinLevel: 1, Focus: "calm"},
	{Key: "seated_forward", Category: "forward", MinLevel: 1, Focus: "flexibility"},
	{Key: "standing_forward", Category: "forward", MinLevel: 1, Focus: "calm"},
	{Key: "thread_needle", Category: "twist", MinLevel: 1, Focus: "flexibility"},
	{Key: "revolved_chair", Category: "twist", MinLevel: 2, Focus: "strength"},
}

func FormatClock(sec int) string {
	if sec < 0 {
		sec = 0
	}
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

func validFocus(f string) string {
	switch f {
	case "strength", "flexibility", "balance", "calm":
		return f
	}
	return "balance"
}

func Analyze(in Input) Report {
	level := in.Level
	if level < 1 {
		level = 1
	}
	if level > 3 {
		level = 3
	}
	focus := validFocus(in.Focus)
	total := int(math.Round(in.DurationMin * 60))
	if total < 600 {
		total = 600
	}
	if total > 5400 {
		total = 5400
	}
	savasana := total / 10
	if savasana < 60 {
		savasana = 60
	}
	warmSec, coolSec := 120, 60+savasana
	available := total - warmSec - coolSec
	holdBase := []int{30, 45, 60}[level-1]
	count := int(math.Round(float64(available) / float64(holdBase+10)))
	if count < 4 {
		count = 4
	}
	if count > 24 {
		count = 24
	}
	hold := available/count - 10 // 10s transition between poses
	if hold < 15 {
		hold = 15
	}
	pool := []Pose{}
	for _, p := range library {
		if p.MinLevel <= level {
			pool = append(pool, p)
		}
	}
	sort.SliceStable(pool, func(i, j int) bool {
		fi, fj := pool[i].Focus == focus, pool[j].Focus == focus
		if fi != fj {
			return fi
		}
		return pool[i].Category < pool[j].Category
	})
	main := []Pose{}
	used := map[string]int{}
	prevCat := ""
	for len(main) < count {
		// Least-used pose whose category differs from the previous one;
		// focus poses come first in the pool, so ties favour the focus.
		picked := -1
		for i, p := range pool {
			if p.Category == prevCat {
				continue
			}
			if picked < 0 || used[p.Key] < used[pool[picked].Key] {
				picked = i
			}
		}
		p := pool[picked]
		p.HoldSec = hold
		main = append(main, p)
		used[p.Key]++
		prevCat = p.Category
	}
	poses := []Pose{}
	for _, p := range warmup {
		p.HoldSec = 60
		poses = append(poses, p)
	}
	poses = append(poses, main...)
	cd := cooldown
	cd[0].HoldSec = 60
	cd[1].HoldSec = savasana
	poses = append(poses, cd...)
	sum, breaths, inten := 0, 0, 0.0
	for _, p := range poses {
		sum += p.HoldSec
		breaths += p.HoldSec / 8
	}
	for _, p := range main {
		inten += float64(p.MinLevel)
	}
	intensity := inten / float64(len(main)) / 3 * 10
	return Report{Poses: poses, TotalSec: sum, Breaths: breaths, Intensity: intensity, Focus: focus, Level: level}
}

func DemoInput() Input { return Input{DurationMin: 30, Level: 2, Focus: "balance"} }
