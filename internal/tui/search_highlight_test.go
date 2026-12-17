package tui

import "testing"

func TestParseHexColor_GivenRGB_WhenParsing_ThenPreservesChannelsWithoutAllocations(t *testing.T) {
	for _, input := range []string{" #01aBff ", "01ABFF"} {
		expected := [3]int{1, 171, 255}
		allocations := testing.AllocsPerRun(100, func() {
			red, green, blue, ok := parseHexColor(input)
			actual := [3]int{red, green, blue}
			if !ok || actual != expected {
				t.Fatalf("parseHexColor(%q): expected %v, actual %v, ok=%t", input, expected, actual, ok)
			}
		})
		if allocations != 0 {
			t.Errorf("parseHexColor(%q): expected 0 allocations, actual %v", input, allocations)
		}
	}
}

func TestParseHexColor_GivenInvalidRGB_WhenParsing_ThenRejectsInput(t *testing.T) {
	for _, input := range []string{"#abc", "#12345678", "12345z", "12 345"} {
		_, _, _, actual := parseHexColor(input)
		if actual {
			t.Errorf("parseHexColor(%q): expected invalid color", input)
		}
	}
}
