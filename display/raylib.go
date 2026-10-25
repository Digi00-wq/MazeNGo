package display

import (
	"MazeNGo/controller"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	fontSize int32 = 20
	text           = "Hello world"
	Maze           = [][]controller.FieldType{{1, 1, 1, 1, 1}, {1, 0, 0, 0, 1}, {1, 1, 0, 0, 1}, {1, 0, 1, 0, 1}, {1, 1, 1, 1, 1}}
	toggle         = 0
)

func InitWindow(args controller.Arguments) {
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
				thingy := 30
				if toggle <= thingy {
					rl.DrawRectangle(basePosX+size*int32(i), basePosY+size*int32(j), size, size, rl.Gold)
					toggle++
				} else {
					rl.DrawRectangle(basePosX+size*int32(i), basePosY+size*int32(j), size, size, rl.White)
					toggle++
				}

				if toggle >= thingy*2 {
					toggle = 0
				}

			}
		}
	}
	rl.EndDrawing()
}

func SetMaze(nweMaze [][]controller.FieldType) {
	Maze = nweMaze
}
