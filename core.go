package main

// ara1964 Thai Flavor Balance Lab — core logic (stdlib only).

import (
	"fmt"
	"math"
)

// Classic taste profiles (0-10) and per-serving seasoning baselines.
type dishSpec struct{ sweet, sour, salty, hot, fishSauce, lime, sugar, chili, tamarind float64 }

var dishes = map[string]dishSpec{
	"tom_yum":     {3, 8, 7, 7, 20, 25, 5, 6, 0},
	"pad_thai":    {7, 6, 6, 5, 30, 25, 20, 4, 30},
	"green_curry": {5, 3, 7, 8, 25, 10, 12, 10, 0},
	"som_tam":     {6, 8, 7, 9, 25, 30, 18, 12, 0},
	"massaman":    {7, 4, 6, 4, 20, 12, 16, 5, 20},
}

type Input struct {
	Dish     string  `json:"dish"`
	Servings float64 `json:"servings"`
	Sweet    float64 `json:"sweet"`
	Sour     float64 `json:"sour"`
	Salty    float64 `json:"salty"`
	Hot      float64 `json:"hot"`
}

type Result struct {
	Dish         string   `json:"dish"`
	Servings     float64  `json:"servings"`
	FishSauceML  float64  `json:"fish_sauce_ml"`
	LimeML       float64  `json:"lime_ml"`
	SugarG       float64  `json:"sugar_g"`
	ChiliG       float64  `json:"chili_g"`
	TamarindML   float64  `json:"tamarind_ml"`
	BalanceScore float64  `json:"balance_score"`
	Dominant     string   `json:"dominant"`
	Warnings     []string `json:"warnings"`
}

func demoInput() Input {
	return Input{Dish: "pad_thai", Servings: 2, Sweet: 7, Sour: 6, Salty: 6, Hot: 5}
}
func round1(v float64) float64 { return math.Round(v*10) / 10 }

func factor(target, base float64) float64 {
	if base <= 0 {
		return target / 5
	}
	f := target / base
	if f < 0.3 {
		f = 0.3
	}
	if f > 2.5 {
		f = 2.5
	}
	return f
}

func plan(in Input) (Result, error) {
	spec, ok := dishes[in.Dish]
	if !ok {
		return Result{}, fmt.Errorf("unknown dish: %s", in.Dish)
	}
	if in.Servings <= 0 || in.Servings > 100 {
		return Result{}, fmt.Errorf("servings must be in (0, 100]")
	}
	for name, v := range map[string]float64{"sweet": in.Sweet, "sour": in.Sour, "salty": in.Salty, "hot": in.Hot} {
		if v < 0 || v > 10 {
			return Result{}, fmt.Errorf("%s must be in [0, 10]", name)
		}
	}
	dev := (math.Abs(in.Sweet-spec.sweet) + math.Abs(in.Sour-spec.sour) +
		math.Abs(in.Salty-spec.salty) + math.Abs(in.Hot-spec.hot)) / 4
	score := 100 - dev*10
	if score < 0 {
		score = 0
	}
	dominant, best := "sweet", in.Sweet
	for name, v := range map[string]float64{"sour": in.Sour, "salty": in.Salty, "hot": in.Hot} {
		if v > best {
			dominant, best = name, v
		}
	}
	warnings := []string{}
	if in.Hot >= 8 {
		warnings = append(warnings, "very_hot")
	}
	if score < 60 {
		warnings = append(warnings, "unbalanced")
	}
	if score < 85 {
		warnings = append(warnings, "taste_gradually")
	}
	s := in.Servings
	return Result{
		Dish: in.Dish, Servings: s,
		FishSauceML:  round1(spec.fishSauce * factor(in.Salty, spec.salty) * s),
		LimeML:       round1(spec.lime * factor(in.Sour, spec.sour) * s),
		SugarG:       round1(spec.sugar * factor(in.Sweet, spec.sweet) * s),
		ChiliG:       round1(spec.chili * factor(in.Hot, spec.hot) * s),
		TamarindML:   round1(spec.tamarind * factor(in.Sour, spec.sour) * s),
		BalanceScore: round1(score), Dominant: dominant, Warnings: warnings,
	}, nil
}
