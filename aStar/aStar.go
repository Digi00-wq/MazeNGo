package astar

import (
	"MazeNGo/controller"
	"math/rand"
	"slices"
	"time"
)

func SolveMaze(field [][]controller.FieldType, args controller.Arguments) {
	if len(field) <= 4 || len(field[0]) <= 4 {
		return
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	startingPoint := controller.Point{X: 1, Y: 1}
	field[startingPoint.X][startingPoint.Y] = controller.FieldStart
	endPoint := controller.Point{X: rng.Intn(len(field)-2) + 1, Y: rng.Intn(len(field[0])-2) + 1}
	for {
		if field[endPoint.X][endPoint.Y] != controller.FieldEmpty {
			endPoint = controller.Point{X: rng.Intn(len(field)-2) + 1, Y: rng.Intn(len(field[0])-2) + 1}
		} else {
			break
		}

	}
	field[endPoint.X][endPoint.Y] = controller.FieldEnd

	start := controller.Point{}
	end := controller.Point{}

	currentMap := make([][]controller.FieldType, args.MazeWidth)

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
	inBounds := func(p controller.Point) bool {
		return p.X >= 0 && p.X < args.MazeWidth && p.Y >= 0 && p.Y < args.MazeHeight
	}

	history := []controller.Point{start}

	makeStep := func(p *controller.Point) bool {
		currentMap[p.X][p.Y] = controller.FieldScanned
		field[p.X][p.Y] = controller.FieldScanned

		//reveal neighbours
		for _, d := range controller.Directions {
			newPoint := controller.Point{X: p.X + d.X, Y: p.Y + d.Y}
			if !inBounds(newPoint) {
				continue
			}
			if currentMap[newPoint.X][newPoint.Y] == controller.FieldUnknown {
				currentMap[newPoint.X][newPoint.Y] = field[newPoint.X][newPoint.Y]
			}
		}

		dirs := getPreferredDirections(*p, end)

		//check if one option is the goal
		for _, d := range dirs {
			next := controller.Point{X: p.X + d.X, Y: p.Y + d.Y}
			if !inBounds(next) {
				continue
			}

			tile := currentMap[next.X][next.Y]
			if tile == controller.FieldEmpty || tile == controller.FieldEnd {
				*p = next
				history = append(history, next)
				return true
			}
		}

		//if no options return
		if len(history) <= 1 {
			return false
		}
		history = history[:len(history)-1]
		*p = history[len(history)-1]
		return true
	}

	currentPos := start
	currentMap[start.X][start.Y] = controller.FieldEmpty

	isOnGoal := false
	for !isOnGoal {

		if !makeStep(&currentPos) {
			break
		}
		if currentPos == end {
			isOnGoal = true
		}

		if args.DoSolvingAnimation {
			time.Sleep(10000000)
		}
	}

}

// decides in  which direction to go
func getPreferredDirections(curr, end controller.Point) []controller.Point {
	dirs := make([]controller.Point, 0, 4)

	if end.Y > curr.Y {
		dirs = append(dirs, controller.Point{X: 0, Y: 1}) // Down
	} else if end.Y < curr.Y {
		dirs = append(dirs, controller.Point{X: 0, Y: -1}) // Up
	}

	if end.X > curr.X {
		dirs = append(dirs, controller.Point{X: 1, Y: 0}) // Right
	} else if end.X < curr.X {
		dirs = append(dirs, controller.Point{X: -1, Y: 0}) // Left
	}

	for _, d := range controller.Directions {
		alreadyAdded := slices.Contains(dirs, d)
		if !alreadyAdded {
			dirs = append(dirs, d)
		}
	}

	return dirs
}
