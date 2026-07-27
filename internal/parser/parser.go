package parser

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const maxStations = 10000

var stationNameRegex = regexp.MustCompile(`^[a-z0-9_]+$`)

type Network struct {
	Stations  map[string]*Station
	Adjacency map[string][]string
}

type Station struct {
	Name string
	X, Y int
}

type Connection struct {
	From, To string
}

type Section int

const (
	None Section = iota
	Stations
	Connections
)

func ParseFile(path string) (*Network, error) {
	network := &Network{
		Stations:  make(map[string]*Station),
		Adjacency: make(map[string][]string),
	}
	seenConnections := make(map[string]struct{})
	seenCoordinates := make(map[string]struct{})
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var section Section
	var sawStations, sawConnections bool
	lineNo := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		switch line {
		case "stations:":
			section = Stations
			sawStations = true
			continue
		case "connections:":
			section = Connections
			sawConnections = true
			continue
		}

		switch section {
		case Stations:
			station, err := ParseStation(line)
			if err != nil {
				return nil, fmt.Errorf("%w on line %d", err, lineNo)
			}
			if _, exists := network.Stations[station.Name]; exists {
				return nil, fmt.Errorf("duplicate station name %q on line %d", station.Name, lineNo)
			}
			key := CoordinateKey(station.X, station.Y)
			if _, exists := seenCoordinates[key]; exists {
				return nil, fmt.Errorf("two stations share coordinates (%d,%d) on line %d", station.X, station.Y, lineNo)
			}
			if len(network.Stations) >= maxStations {
				return nil, fmt.Errorf("map contains more than %d stations", maxStations)
			}
			seenCoordinates[key] = struct{}{}
			network.Stations[station.Name] = station
		case Connections:
			connection, err := ParseConnection(line)
			if err != nil {
				return nil, fmt.Errorf("%w on line %d", err, lineNo)
			}
			if _, ok := network.Stations[connection.From]; !ok {
				return nil, fmt.Errorf("connection on line %d references unknown station %q", lineNo, connection.From)
			}
			if _, ok := network.Stations[connection.To]; !ok {
				return nil, fmt.Errorf("connection on line %d references unknown station %q", lineNo, connection.To)
			}
			key := ConnectionKey(connection.From, connection.To)
			if _, exists := seenConnections[key]; exists {
				return nil, fmt.Errorf("duplicate connection between %s and %s on line %d", connection.From, connection.To, lineNo)
			}
			seenConnections[key] = struct{}{}
			network.Adjacency[connection.From] = append(network.Adjacency[connection.From], connection.To)
			network.Adjacency[connection.To] = append(network.Adjacency[connection.To], connection.From)
		default:
			return nil, fmt.Errorf("unexpected content on line %d before any section header", lineNo)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if !sawStations {
		return nil, fmt.Errorf("map has no %q section", "stations:")
	}
	if !sawConnections {
		return nil, fmt.Errorf("map has no %q section", "connections:")
	}
	return network, nil
}

func ParseConnection(line string) (*Connection, error) {
	parts := strings.Split(line, "-")
	if len(parts) != 2 {
		return nil, fmt.Errorf("connection %q must contain exactly 2 fields", line)
	}

	from := strings.TrimSpace(parts[0])
	to := strings.TrimSpace(parts[1])
	if from == "" || to == "" {
		return nil, fmt.Errorf("invalid connection %q", line)
	}

	connection := Connection{
		From: from,
		To:   to,
	}
	return &connection, nil
}

func ParseStation(line string) (*Station, error) {
	parts := strings.Split(line, ",")
	if len(parts) != 3 {
		return nil, fmt.Errorf("station %q must contain exactly 3 fields", line)
	}

	name := strings.TrimSpace(parts[0])
	xStr := strings.TrimSpace(parts[1])
	yStr := strings.TrimSpace(parts[2])
	if !stationNameRegex.MatchString(name) {
		return nil, fmt.Errorf("invalid station name %q", name)
	}
	x, err := strconv.Atoi(xStr)
	if err != nil {
		return nil, fmt.Errorf("x coordinate %q is not a valid integer", xStr)
	}
	if x <= 0 {
		return nil, fmt.Errorf("x coordinate %d must be a positive integer", x)
	}
	y, err := strconv.Atoi(yStr)
	if err != nil {
		return nil, fmt.Errorf("y coordinate %q is not a valid integer", yStr)
	}
	if y <= 0 {
		return nil, fmt.Errorf("y coordinate %d must be a positive integer", y)
	}
	station := Station{
		Name: name,
		X:    x,
		Y:    y,
	}
	return &station, nil
}

func ConnectionKey(from, to string) string {
	if from > to {
		from, to = to, from
	}
	return from + "-" + to
}

func CoordinateKey(x, y int) string {
	return strconv.Itoa(x) + "," + strconv.Itoa(y)
}
