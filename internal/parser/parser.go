package parser

type Network struct {
	Stations   map[string]Station
	Adjancency map[string][]string
}

type Station struct {
	Name string
	x, y int
}

func ParseFile(path string) (*Network, error) {
	return &Network{}, nil
}
