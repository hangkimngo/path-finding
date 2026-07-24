package parser

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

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
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		switch line {
		case "stations:":
			section = Stations
			continue
		case "connections:":
			section = Connections
			continue
		}

		switch section {
		case Stations:
			station, err := ParseStation(line)
			if err != nil {
				return nil, err
			}
			if _, exists := network.Stations[station.Name]; exists {
				return nil, errors.New("duplicate station name")
			}
			key := CoordinateKey(station.X, station.Y)
			if _, exists := seenCoordinates[key]; exists {
				return nil, errors.New("duplicate station coordinates")
			}
			seenCoordinates[key] = struct{}{}
			network.Stations[station.Name] = station
		case Connections:
			connection, err := ParseConnection(line)
			if err != nil {
				return nil, err
			}
			if _, ok := network.Stations[connection.From]; !ok {
				return nil, errors.New("connection references unknown station: " + connection.From)
			}
			if _, ok := network.Stations[connection.To]; !ok {
				return nil, errors.New("connection references unknown station: " + connection.To)
			}
			key := ConnectionKey(connection.From, connection.To)
			if _, exists := seenConnections[key]; exists {
				return nil, errors.New("duplicate connection")
			}
			seenConnections[key] = struct{}{}
			network.Adjacency[connection.From] = append(network.Adjacency[connection.From], connection.To)
			network.Adjacency[connection.To] = append(network.Adjacency[connection.To], connection.From)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return network, nil
}

func ParseConnection(line string) (*Connection, error) {
	parts := strings.Split(line, "-")
	if len(parts) != 2 {
		return nil, errors.New("connection must contain exactly 2 fields")
	}

	from := strings.TrimSpace(parts[0])
	to := strings.TrimSpace(parts[1])
	if from == "" || to == "" {
		return nil, errors.New("invalid connection")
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
		return nil, errors.New("station must contain exactly 3 fields")
	}

	name := strings.TrimSpace(parts[0])
	xStr := strings.TrimSpace(parts[1])
	yStr := strings.TrimSpace(parts[2])
	if !stationNameRegex.MatchString(name) {
		return nil, errors.New("invalid station name")
	}
	x, err := strconv.Atoi(xStr)
	if err != nil {
		return nil, errors.New("invalid x coordinate")
	}
	if x <= 0 {
		return nil, fmt.Errorf("%s's x coordinate must be a positive integer ", name)
	}
	y, err := strconv.Atoi(yStr)
	if err != nil {
		return nil, errors.New("invalid y coordinate")
	}
	if y <= 0 {
		return nil, errors.New("y coordinate must be a positive integer")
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
