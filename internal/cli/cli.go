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
		return Args{}, fmt.Errorf("Map path argument is empty")
	}
	if start == "" {
		return Args{}, fmt.Errorf("Start argument is empty")
	}
	if end == "" {
		return Args{}, fmt.Errorf("End argument is empty")
	}
	if trainsStr == "" {
		return Args{}, fmt.Errorf("Trains argument is empty")
	}

	trains, err := strconv.Atoi(trainsStr)
	if err != nil {
		return Args{}, fmt.Errorf("invalid trains value: %s", trainsStr)
	}
	if !isPositive(trains) {
		return Args{}, fmt.Errorf("trains value must be positive, got %d", trains)
	}

	return Args{MapPath: path, Start: start, End: end, Trains: trains}, nil
}

func isEmpty(v string) bool {
	if v == "" {
		return true
	}
	return false
}

func isPositive(v int) bool {
	if v < 0 {
		return false
	}
	return true
}
