package astar

import (
	"MazeNGo/controller"
)

func SolveMaze(field [][]controller.FieldType, args controller.Arguments) {
	if len(field) <= 4 || len(field[0]) <= 4 {
		return
	}

	start := controller.Point{}
	end := controller.Point{}

	currentMap := make([][]controller.FieldType, args.MazeWidth)

	// Make empty field and get start/ end points
	for x := range args.MazeWidth {
		currentMap[x] = make([]controller.FieldType, args.MazeHeight)
		for y := range args.MazeHeight {
			switch field[x][y] {
			case controller.FieldStart:
				start.X = x
				start.Y = y
			case controller.FieldEnd:
				end.X = x
				end.Y = y
			default:
				currentMap[x][y] = controller.FieldUnknown
			}
		}
	}

	wayPoint := controller.NewQueue[controller.Point]()
	wayPoint.Push(start)

	//1. set the basic way, prefer verticality over horizontallity
	//    meaning:
	//    |--S-------|
	//    |----------|
	//    |E---------|
	//    |----------|
	//    from S first go downn to height of E then go left

	makeStep := func(p *controller.Point) {
		for _, d := range controller.Directions {
			newPoint := controller.Point{X: p.X + d.X, Y: p.Y + d.Y}
			if field[newPoint.X][newPoint.Y] != controller.FieldEnd {
				currentMap[newPoint.X][newPoint.Y] = field[newPoint.X][newPoint.Y]
			}
		}
		//TODO:
	}

	currentPos := start
	currentMap[start.X][start.Y] = controller.FieldEmpty

	isOnGoal := false
	for !isOnGoal {

		makeStep(&currentPos)

		if currentPos == end {
			isOnGoal = true
		}
	}

}
