package cli

import (
	"fmt"
	"strconv"
)

type Args struct {
	MapPath string
	Start   string
	End     string
	Trains  int
}

func Parse(argv []string) (Args, error) {

	if len(argv) != 4 {
		return Args{}, fmt.Errorf("expected 4 arguments, got %d", len(argv))
	}

	path, start, end, trainsStr := argv[0], argv[1], argv[2], argv[3]

	if path == "" {
		return Args{}, fmt.Errorf("map path argument is empty")
	}
	if start == "" {
		return Args{}, fmt.Errorf("start argument is empty")
	}
	if end == "" {
		return Args{}, fmt.Errorf("end argument is empty")
	}
	if trainsStr == "" {
		return Args{}, fmt.Errorf("number of trains argument is empty")
	}

	trains, err := strconv.Atoi(trainsStr)
	if err != nil {
		return Args{}, fmt.Errorf("number of trains %q is not a valid integer", trainsStr)
	}
	if !isPositive(trains) {
		return Args{}, fmt.Errorf("number of trains must be a positive integer, got %d", trains)
	}

	return Args{MapPath: path, Start: start, End: end, Trains: trains}, nil
}

func isPositive(v int) bool {
	return v > 0
}
