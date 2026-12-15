package main

import (
	"MazeNGo/aStar"
	"MazeNGo/controller"
	"MazeNGo/dfs"
	"MazeNGo/display"
	"MazeNGo/prim"
	"fmt"
	"strconv"
)

func main() {
	args := controller.Arguments{Field: make(chan [][]controller.FieldType),
		WidthChannel: make(chan int, 1), HeightChannel: make(chan int, 1),
		CreationType: controller.PRIMS, SolvingType: controller.SINGLE_THREADED_DFS,
		MazeWidth: 21, MazeHeight: 21, DoSolvingAnimation: true, DoCreationAnimation: false,
	}

	go makeMaze(args)
	display.InitWindow(args)
}

func makeMaze(args controller.Arguments) {
	args.SolvingType = controller.A_STAR
	for {
		var input string
		fmt.Scanln(&input)
		if input != "" {
			_, err := strconv.Atoi(input)
			if err != nil {
				continue
			}
		}
		for {
			select {
			case args.MazeWidth = <-args.WidthChannel:
			case args.MazeHeight = <-args.HeightChannel:
			default:
				goto create
			}
		}
	create:
		var maze [][]controller.FieldType
		switch args.CreationType {
		case controller.PRIMS:
			maze = prim.CreateMaze(args)
		}
		switch args.SolvingType {
		case controller.SINGLE_THREADED_DFS:
			go dfs.SolveMaze(maze, args)
		case controller.A_STAR:
			go astar.SolveMaze(maze, args)
		}
	}
}
