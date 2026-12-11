package controller

type MazeCreation int

const (
	PRIMS MazeCreation = iota // 0
	KRUSKAL
	//TODO: add other maze algorythems
)

type MazeSolving int

const (
	SINGLE_THREADED_DFS MazeSolving = iota // 0
	//TODO: add other maze algorythems
)

type FieldType int

const (
	FieldEmpty   FieldType = iota // 0
	FieldWall                     // 1
	FieldScanned                  // 2
	FieldStart                    // 3
	FieldEnd                      // 4
)

type Point struct {
	X, Y int
}

var Directions = []Point{
	{X: 0, Y: -1}, // North
	{X: 0, Y: 1},  // South
	{X: -1, Y: 0}, // West
	{X: 1, Y: 0},  // East
}

type Arguments struct {
	Field               chan [][]FieldType
	WidthChannel        chan int
	HeightChannel       chan int
	CreationType        MazeCreation
	SolvingType         MazeSolving
	MazeWidth           int
	MazeHeight          int
	DoSolvingAnimation  bool
	DoCreationAnimation bool
}
