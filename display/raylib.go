package display

import (
	"MazeNGo/controller"
	"MazeNGo/kruskal"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	fontSize int32 = 20
	Maze           = [][]controller.FieldType{{1, 1, 1, 1, 1}, {1, 0, 0, 0, 1}, {1, 1, 0, 0, 1}, {1, 0, 1, 0, 1}, {1, 1, 1, 1, 1}}
	//switch for blinking goal
	blinkCount = 0
)

func InitWindow(args controller.Arguments) {
	var ds = kruskal.NewDisjointSet()
	ds.Add(controller.Point{X: 1, Y: 1})
	ds.Add(controller.Point{X: 2, Y: 2})
	ds.Add(controller.Point{X: 3, Y: 3})
	ds.Add(controller.Point{X: 4, Y: 4})
	ds.Add(controller.Point{X: 5, Y: 5})

	ds.Union(controller.Point{X: 1, Y: 1}, controller.Point{X: 2, Y: 2})
	ds.Union(controller.Point{X: 2, Y: 2}, controller.Point{X: 4, Y: 4})
	ds.Union(controller.Point{X: 5, Y: 5}, controller.Point{X: 3, Y: 3})
	ds.Union(controller.Point{X: 1, Y: 1}, controller.Point{X: 4, Y: 4})
	ds.Union(controller.Point{X: 3, Y: 3}, controller.Point{X: 2, Y: 2})

	rl.SetConfigFlags(rl.FlagWindowResizable)
	rl.InitWindow(200, 100, "MazeNGo")
	rl.SetTargetFPS(120)
	windowWidth := rl.GetRenderWidth()
	windowHeight := rl.GetRenderHeight()
	args.WidthChannel <- (windowWidth-100)/20 - 1
	args.HeightChannel <- (windowHeight-100)/20 - 1
	for !rl.WindowShouldClose() {
		if windowWidth != rl.GetRenderWidth() {
			windowWidth = rl.GetRenderWidth()
			select {
			case <-args.WidthChannel:
			default:
			}
			if ((windowWidth-100)/20)%2 == 0 {
				args.WidthChannel <- (windowWidth-100)/20 - 1
			} else {
				args.WidthChannel <- (windowWidth - 100) / 20
			}
		}
		if windowHeight != rl.GetRenderHeight() {
			windowHeight = rl.GetRenderHeight()
			select {
			case <-args.HeightChannel:
			default:
			}
			if ((windowHeight-100)/20)%2 == 0 {

				args.HeightChannel <- (windowHeight-100)/20 - 1
			} else {

				args.HeightChannel <- (windowHeight - 100) / 20
			}
		}
		select {
		case updatedMaze := <-args.Field:
			Maze = updatedMaze
		default:
		}
		updateField(Maze)
	}

}

func getMiddleHeight() int32 {
	return int32(rl.GetRenderHeight()/2) - fontSize/2
}

func getMiddleWidth() int32 {
	return int32(rl.GetRenderWidth()/2) - fontSize*3
}

func updateField(maze [][]controller.FieldType) {

	var basePosX int32 = 50
	var basePosY int32 = 50
	var size int32 = 20
	rl.BeginDrawing()
	rl.ClearBackground(rl.White)
	for i := range maze {
		for j := range maze[0] {
			switch maze[i][j] {
			case controller.FieldWall:
				rl.DrawRectangle(basePosX+size*int32(i), basePosY+size*int32(j), size, size, rl.Black)
			case controller.FieldEmpty:
				rl.DrawRectangle(basePosX+size*int32(i), basePosY+size*int32(j), size, size, rl.Red)
			case controller.FieldScanned:
				rl.DrawRectangle(basePosX+size*int32(i), basePosY+size*int32(j), size, size, rl.Green)
			case controller.FieldStart:
				rl.DrawRectangle(basePosX+size*int32(i), basePosY+size*int32(j), size, size, rl.Gold)
			case controller.FieldEnd:
				currentCount := 30
				if blinkCount <= currentCount {
					rl.DrawRectangle(basePosX+size*int32(i), basePosY+size*int32(j), size, size, rl.Gold)
					blinkCount++
				} else {
					rl.DrawRectangle(basePosX+size*int32(i), basePosY+size*int32(j), size, size, rl.White)
					blinkCount++
				}

				if blinkCount >= currentCount*2 {
					blinkCount = 0
				}

			}
		}
	}
	rl.EndDrawing()
}

func SetMaze(nweMaze [][]controller.FieldType) {
	Maze = nweMaze
}
