package main

import (
	"MazeNGo/dfs"
	"MazeNGo/display"
	"MazeNGo/prim"
	"fmt"
	"strconv"
)

type MazeCreation int

const (
	PRIMS MazeCreation = iota // 0
	//TODO: add other maze algorythems
)

type MazeSolving int

const (
	SINGLE_THREADED_DFS MazeSolving = iota // 0
	//TODO: add other maze algorythems
)

func main() {
	field := make(chan [][]prim.FieldType)
	width := make(chan int, 1)
	height := make(chan int, 1)

	go makeMaze(field, width, height)
	display.InitWindow(field, width, height)
}

func makeMaze(field chan [][]prim.FieldType, width chan int, height chan int) {
	var newWidth int = 21
	var newHeight int = 21
	var creationType MazeCreation = PRIMS
	var solvingType MazeSolving = SINGLE_THREADED_DFS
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
			case newWidth = <-width:
			case newHeight = <-height:
			default:
				goto create
			}
		}
	create:
		var maze [][]prim.FieldType
		switch creationType {
		case PRIMS:
			maze = prim.CreateMaze(field, newWidth, newHeight)
		}
		switch solvingType {
		case SINGLE_THREADED_DFS:
			go dfs.SolveMaze(maze)
		}
	}
}
