package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeMap(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "map.txt")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write fixture: %v", err)
	}
	return path
}

func TestParseFile_Valid(t *testing.T) {
	path := writeMap(t, `stations:
waterloo,3,1
victoria,6,7

connections:
waterloo-victoria
`)
	network, err := ParseFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(network.Stations) != 2 {
		t.Fatalf("expected 2 stations, got %d", len(network.Stations))
	}
	if len(network.Adjacency["waterloo"]) != 1 {
		t.Fatalf("expected waterloo to have 1 neighbour")
	}
}

func TestParseFile_Errors(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		{
			"missing stations section",
			"connections:\nwaterloo-victoria\n",
		},
		{
			"missing connections section",
			"stations:\nwaterloo,3,1\nvictoria,6,7\n",
		},
		{
			"duplicate station name",
			"stations:\nwaterloo,3,1\nwaterloo,6,7\nconnections:\n",
		},
		{
			"duplicate coordinates",
			"stations:\nwaterloo,3,1\nvictoria,3,1\nconnections:\n",
		},
		{
			"invalid station name",
			"stations:\nWaterloo,3,1\nconnections:\n",
		},
		{
			"non-positive x coordinate",
			"stations:\nwaterloo,0,1\nconnections:\n",
		},
		{
			"non-positive y coordinate",
			"stations:\nwaterloo,3,0\nconnections:\n",
		},
		{
			"non-integer coordinate",
			"stations:\nwaterloo,a,1\nconnections:\n",
		},
		{
			"connection references unknown station",
			"stations:\nwaterloo,3,1\nconnections:\nwaterloo-nowhere\n",
		},
		{
			"duplicate connection",
			"stations:\nwaterloo,3,1\nvictoria,6,7\nconnections:\nwaterloo-victoria\nwaterloo-victoria\n",
		},
		{
			"duplicate connection reversed",
			"stations:\nwaterloo,3,1\nvictoria,6,7\nconnections:\nwaterloo-victoria\nvictoria-waterloo\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeMap(t, tc.content)
			_, err := ParseFile(path)
			if err == nil {
				t.Fatalf("expected an error, got nil")
			}
		})
	}
}

func TestParseFile_MaxStations(t *testing.T) {
	var b strings.Builder
	b.WriteString("stations:\n")
	for i := 0; i <= maxStations; i++ {
		fmt.Fprintf(&b, "s%d,1,%d\n", i, i+1)
	}
	b.WriteString("connections:\n")

	path := writeMap(t, b.String())
	_, err := ParseFile(path)
	if err == nil {
		t.Fatalf("expected an error for more than %d stations, got nil", maxStations)
	}
}
