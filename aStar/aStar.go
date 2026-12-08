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

	currentMap := make([][]controller.FieldType, args.MazeWidth, args.MazeHeight)

	for x := range args.MazeWidth {
		currentMap[x] = make([]controller.FieldType, args.MazeHeight)
		for y := range args.MazeHeight {
			if y == 0 || x == 0 || x == args.MazeWidth-1 || y == args.MazeHeight-1 {
				currentMap[x][y] = controller.FieldWall
				continue
			}
			if field[x][y] == controller.FieldWall {
				currentMap[x][y] = controller.FieldEmpty
			}
			currentMap[x][y] = field[x][y]
			if field[x][y] == controller.FieldStart {
				start.X = x
				start.Y = y
			}
			if field[x][y] == controller.FieldEnd {
				end.X = x
				end.Y = y
			}
		}
	}

	wayPoint := controller.NewQueue[controller.Point]()
	wayPoint.Push(start)

	calculateWay := func() {
		if end != wayPoint.PeekLast() {

		}
		//1. check if current way is possible, if it's not
		//   possible/not completed continue with step 2
		//2. make new way and add to queue step by step
	}

	calculateWay()

	walkStep := func() {
		//1. try to walk the step and update our current map
		//2. recalculate path
	}

	walkStep()

}
