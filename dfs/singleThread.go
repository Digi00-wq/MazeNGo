package dfs

import (
	"MazeNGo/controller"
	"errors"
	"math/rand"
	"slices"
	"time"
)

type waypoints struct {
	ways         []controller.Point
	currentPoint controller.Point
}

type Stack[T any] struct {
	values []T
}

func NewStack[T any]() *Stack[T] {
	return &Stack[T]{
		values: make([]T, 0),
	}
}

func (s *Stack[T]) Push(item T) {
	s.values = append(s.values, item)
}

func (s *Stack[T]) Pop() (T, error) {
	var zero T
	if len(s.values) == 0 {
		return zero, errors.New("stack is empty")
	}

	index := len(s.values) - 1
	item := s.values[index]
	s.values = s.values[:index]

	return item, nil
}

func (s *Stack[T]) Len() int {
	return len(s.values)
}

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
	visited := make([]controller.Point, 0)

	waypointStack := NewStack[waypoints]()

	isVisited := func(p controller.Point) bool {
		return slices.Contains(visited, p)
	}

	isValid := func(p controller.Point) bool {
		return p.X >= 0 && p.X < len(field) && p.Y >= 0 && p.Y < len(field[0])
	}

	addWaypoint := func(p controller.Point) {
		visited = append(visited, p)
		directionPoint := waypoints{ways: make([]controller.Point, 0), currentPoint: p}

		for _, d := range controller.Directions {
			newPoint := controller.Point{X: p.X + d.X, Y: p.Y + d.Y}
			if isValid(newPoint) && field[newPoint.X][newPoint.Y] != controller.FieldWall && !isVisited(newPoint) {
				directionPoint.ways = append(directionPoint.ways, newPoint)
			}
		}
		waypointStack.Push(directionPoint)
	}

	addWaypoint(startingPoint)

	for waypointStack.Len() > 0 {
		returnValue, err := waypointStack.Pop()
		if err != nil {
			break
		}

		if len(returnValue.ways) == 0 {
			continue
		}

		idx := rng.Intn(len(returnValue.ways))
		newPoint := returnValue.ways[idx]

		returnValue.ways[idx] = returnValue.ways[len(returnValue.ways)-1]
		returnValue.ways = returnValue.ways[:len(returnValue.ways)-1]

		if len(returnValue.ways) > 0 {
			waypointStack.Push(returnValue)
		}

		if isVisited(newPoint) {
			continue
		}

		if newPoint == endPoint {
			return
		}
		addWaypoint(newPoint)

		field[newPoint.X][newPoint.Y] = controller.FieldScanned
		if args.DoSolvingAnimation {
			time.Sleep(10000000)
		}
	}
}
