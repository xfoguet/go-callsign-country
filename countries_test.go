package go_callsign_country

import "testing"

func TestGetCountryFromCallsign(t *testing.T) {
	tests := []struct {
		name     string
		callsign string
		want     string
	}{
		{"single-letter prefix exact match", "K", "United States of America"},
		{"single-letter prefix lowercase", "k", "United States of America"},
		{"prefix key already containing a digit", "9M2AB", "West Malaysia"},
		{"prefix key with trailing digit before letters", "SV5AB", "Dodecanese"},
		{"prefix key with a zero digit", "OH0X", "Åland Islands"},
		{"prefix key with lone digit country code", "R1F", "European Russia"},
		{"prefix with slash and no digits", "FT/G", "Glorioso Islands"},
		{"prefix with slash, lowercase", "ft/g", "Glorioso Islands"},
		{"three-character digit-containing key", "3B6", "Agaléga and Saint Brandon"},
		{"unknown prefix", "ZZ9ABC", ""},
		{"empty callsign", "", ""},
		{"non-alphanumeric garbage", "???", ""},
		{
			// extractPrefix stops at the first digit when the callsign has
			// only one, so a common "letter + area digit + suffix" callsign
			// like a real-world US amateur radio callsign resolves to "K1",
			// which isn't a key in the map, and the lookup misses.
			"typical single-digit-area callsign is not resolved",
			"K1ABC",
			"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetCountryFromCallsign(tt.callsign); got != tt.want {
				t.Errorf("GetCountryFromCallsign(%q) = %q, want %q", tt.callsign, got, tt.want)
			}
		})
	}
}

func TestExtractPrefix(t *testing.T) {
	tests := []struct {
		name     string
		callsign string
		want     string
	}{
		{"empty string", "", ""},
		{"letters only, no digits", "ABC", "ABC"},
		{"single letter, no digits", "K", "K"},
		{"one digit at the end", "K1", "K1"},
		{"one digit followed by letters", "K1ABC", "K1"},
		{"lowercase input is uppercased", "k1abc", "K1"},
		{"two letters then one digit", "VP2M", "VP2"},
		{"digit, letter, digit", "4X1AB", "4X1"},
		{"two adjacent digits", "12345", "12"},
		{"single digit", "5", "5"},
		{"no digits with slash", "FT/G", "FT/G"},
		{"digit before slash stops at first digit", "R1/F", "R1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractPrefix(tt.callsign); got != tt.want {
				t.Errorf("extractPrefix(%q) = %q, want %q", tt.callsign, got, tt.want)
			}
		})
	}
}
