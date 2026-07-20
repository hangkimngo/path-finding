package visualizer

import "pathfinder/internal/scheduler"

func (v *Visualizer) InitTrainPositions(start string, trains int) {
	for i := 1; i <= trains; i++ {
		v.TrainPositions[i] = start
	}
}

// UpdateTrainPositions updates each train's current station
// after one simulation turn.
func (v *Visualizer) UpdateTrainPositions(turn []scheduler.Move) {
	for _, move := range turn {
		v.TrainPositions[move.TrainID] = move.Station
	}
}

func (v *Visualizer) GetOccupancy() map[string][]int {
	occupancy := make(map[string][]int)

	for trainID, station := range v.TrainPositions {
		occupancy[station] = append(occupancy[station], trainID)
	}
	return occupancy
}
