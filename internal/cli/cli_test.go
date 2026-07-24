package cli

import "testing"

func TestParse_Valid(t *testing.T) {
	args, err := Parse([]string{"map.txt", "start", "end", "4"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Args{MapPath: "map.txt", Start: "start", End: "end", Trains: 4}
	if args != want {
		t.Fatalf("got %+v, want %+v", args, want)
	}
}

func TestParse_Errors(t *testing.T) {
	cases := []struct {
		name string
		argv []string
	}{
		{"too few arguments", []string{"map.txt", "start", "end"}},
		{"too many arguments", []string{"map.txt", "start", "end", "4", "extra"}},
		{"empty map path", []string{"", "start", "end", "4"}},
		{"empty start", []string{"map.txt", "", "end", "4"}},
		{"empty end", []string{"map.txt", "start", "", "4"}},
		{"empty trains", []string{"map.txt", "start", "end", ""}},
		{"non-integer trains", []string{"map.txt", "start", "end", "abc"}},
		{"zero trains", []string{"map.txt", "start", "end", "0"}},
		{"negative trains", []string{"map.txt", "start", "end", "-2"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(tc.argv)
			if err == nil {
				t.Fatalf("expected an error, got nil")
			}
		})
	}
}
