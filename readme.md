# stations-pathfinder

A command-line path-finding tool that calculates the most efficient way to move a number of trains from a start station to an end station across a rail network, minimising the total number of train-movement turns.

## Project overview

A train dispatcher needs to move large numbers of sports fans from their home city to the capital ahead of a major final. The rail network uses **fixed-block signalling**: only one train may occupy a section of track (a block between two stations) at a time, and every intermediate station can hold only a single train at once.

This program reads a network map, then schedules train movements so that all trains reach the destination in the fewest possible turns. Because a single route can only carry one train per turn, the pathfinder often has to spread trains across **multiple parallel routes** to maximise throughput.

Key rules the scheduler respects:

- **Start and end stations** can hold unlimited trains.
- **Every other station** can hold only one train at a time and must be empty before another train enters it.
- **Each track** may be used at most once per turn.
- **Each train** moves at most once per turn.

## Requirements

- [Go](https://go.dev/) 1.20 or later.

## Setup and installation

Clone or copy the project, then from the project root:

```bash
go build -o stations-pathfinder .
```

Or run it directly without building a binary (see below).

## Usage

```bash
go run . [path to file containing network map] [start station] [end station] [number of trains]
```

- `path to network map` — file describing stations and connections (see format below).
- `start station` — name of the station trains depart from.
- `end station` — name of the station trains travel to.
- `number of trains` — a positive integer.

### Example

Given `network.map`:

```
stations:
# south stations
waterloo  , 3 , 1
victoria,6,7

# north stations
euston,11,23
st_pancras,5,15 # international

connections:
waterloo -victoria
waterloo- euston
st_pancras-euston
victoria-st_pancras
```

Run:

```bash
$ go run . network.map waterloo st_pancras 4
T1-victoria T2-euston
T1-st_pancras T2-st_pancras T3-victoria T4-euston
T3-st_pancras T4-st_pancras
```

Each line represents one turn, and each token (`T<n>-<station>`) is a single train's move during that turn. The number of lines equals the number of turns required.

Counting turns:

```bash
$ go run . network.map waterloo st_pancras 4 | wc -l
3
```

## Network map format

The map file has two sections: `stations:` and `connections:`.

### Stations

The stations section begins with the line `stations:`. Each station is described on its own line by three comma-separated values:

- **Name** — lower-case letters, numbers and underscores (`_`) only.
- **X coordinate** — a positive integer.
- **Y coordinate** — a positive integer.

```
stations:
waterloo,3,1
victoria,6,7
euston,11,23
st_pancras,5,15
```

Coordinates are not used for path-finding (distance is irrelevant to turn count) but are validated and may be used for bonus visualisation.

The maximum supported map size is **10,000 stations**.

### Connections

The connections section begins with the line `connections:`. Each line links two stations by name, separated by a hyphen (`-`). Connections are bidirectional — a train may travel either way along the track.

```
connections:
waterloo-victoria
waterloo-euston
st_pancras-euston
victoria-st_pancras
```

A station may connect to many others, but there can be at most one connection between any pair of stations.

### Comments and whitespace

- Anything after a `#` on a line (whole or partial) is a comment and is ignored.
- Blank lines and horizontal whitespace between valid tokens are ignored.

## Error handling

The program prints at least `Error` to **stderr** and exits gracefully on any of the following:

- Incorrect number of command-line arguments.
- Start station does not exist.
- End station does not exist.
- Start and end station are the same.
- No path between the start and end stations.
- Duplicate connections (including reversed duplicates).
- Number of trains is not a valid positive integer.
- Coordinates that are not valid positive integers.
- Two stations sharing the exact same coordinates.
- A connection referencing a station that does not exist.
- Duplicate station names.
- Invalid station names.

The program is designed never to hang, loop infinitely, run out of memory, or crash unexpectedly — regardless of input (including maps with cycles or very large networks).

### Enhanced error messages (bonus)

Where possible, errors include a human-readable description rather than a bare `Error`, for example:

```
Error: start station does not exist
```

## Design notes

- The map is parsed into a graph structure (stations as nodes, connections as edges) with validation performed as the file is read.
- Multiple shortest paths are found and combined so that trains can be distributed across non-conflicting routes, maximising the number of trains moving simultaneously and minimising total turns.
- Single-occupancy of intermediate stations and single-use-per-turn of tracks are enforced during scheduling so that no two trains ever conflict.
- Performance is a review criterion, so the implementation is built to handle large networks (up to the 10k-station limit) within reasonable time and memory.

## Bonus functionality

Any additional features are opt-in and do not change the default behaviour. They can be enabled via extra feature flags, command-line arguments, or separate builds. Examples that may be included:

- Enhanced, descriptive error messages.
- Coordinate-based visualisation of the network.

## Deliverables

- All source code and configuration files.
- This README.

During review, be prepared to demonstrate the program, explain the code and design choices, and discuss challenges encountered and how they were resolved.
