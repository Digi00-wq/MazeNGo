package prim

import (
	"MazeNGo/controller"
	"math/rand"
	"time"
)

type Edges struct {
	Wall   controller.Point
	Target controller.Point
}

func CreateMaze(args controller.Arguments) [][]controller.FieldType {
	if args.MazeWidth < 5 {
		args.MazeWidth = 5
	}
	if args.MazeHeight < 5 {
		args.MazeHeight = 5
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	field := make([][]controller.FieldType, args.MazeWidth)
	for x := range args.MazeWidth {
		field[x] = make([]controller.FieldType, args.MazeHeight)
		for y := range args.MazeHeight {
			field[x][y] = controller.FieldWall
		}
	}

	startingCell := controller.Point{X: 1, Y: 1}
	field[startingCell.X][startingCell.Y] = controller.FieldEmpty

	var mazeDirections []Edges

	addToList := func(p controller.Point) {
		for _, d := range controller.Directions {
			target := controller.Point{X: p.X + d.X*2, Y: p.Y + d.Y*2}
			if InBounds(target, args.MazeWidth, args.MazeHeight) && field[target.X][target.Y] == controller.FieldWall {
				wall := controller.Point{X: p.X + d.X, Y: p.Y + d.Y}
				mazeDirections = append(mazeDirections, Edges{Wall: wall, Target: target})
			}
		}
	}

	addToList(startingCell)

	for len(mazeDirections) > 0 {
		idx := rng.Intn(len(mazeDirections))
		edge := mazeDirections[idx]

		mazeDirections[idx] = mazeDirections[len(mazeDirections)-1]
		mazeDirections = mazeDirections[:len(mazeDirections)-1]

		if field[edge.Target.X][edge.Target.Y] == controller.FieldWall {
			field[edge.Wall.X][edge.Wall.Y] = controller.FieldEmpty
			field[edge.Target.X][edge.Target.Y] = controller.FieldEmpty

			addToList(edge.Target)
		}
		if args.DoCreationAnimation {
			time.Sleep(100) // animation time
			args.Field <- field
		}
	}

	args.Field <- field
	return field
}

func InBounds(p controller.Point, width, height int) bool {
	return p.X > 0 && p.X < width-1 && p.Y > 0 && p.Y < height-1
}
