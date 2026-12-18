package main

import "testing"

func TestDemoBalance(t *testing.T) {
	res, err := plan(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if res.FishSauceML != 60 || res.LimeML != 50 || res.SugarG != 40 || res.BalanceScore != 100 || res.Dominant != "sweet" {
		t.Fatalf("unexpected demo: %+v", res)
	}
}
func TestHotterScalesChili(t *testing.T) {
	res, _ := plan(Input{Dish: "pad_thai", Servings: 1, Sweet: 7, Sour: 6, Salty: 6, Hot: 10})
	if res.ChiliG != 8 {
		t.Fatalf("chili=%v want 8", res.ChiliG)
	}
	found := false
	for _, w := range res.Warnings {
		if w == "very_hot" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing very_hot warning")
	}
}
func TestValidation(t *testing.T) {
	for _, in := range []Input{{Dish: "pizza", Servings: 1}, {Dish: "som_tam", Servings: 0}, {Dish: "som_tam", Servings: 1, Hot: 11}} {
		if _, err := plan(in); err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}
func TestUnbalanced(t *testing.T) {
	res, _ := plan(Input{Dish: "tom_yum", Servings: 2, Sweet: 10, Sour: 0, Salty: 0, Hot: 0})
	if res.BalanceScore >= 60 {
		t.Fatalf("score=%v", res.BalanceScore)
	}
}
