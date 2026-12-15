package controller

import (
	"errors"
)

type MazeCreation int

const (
	PRIMS MazeCreation = iota // 0
	//TODO: add other maze algorythems
)

type MazeSolving int

const (
	SINGLE_THREADED_DFS MazeSolving = iota // 0
	A_STAR
	//TODO: add other maze algorythems
)

type FieldType int

const (
	FieldEmpty   FieldType = iota // 0
	FieldWall                     // 1
	FieldScanned                  // 2
	FieldStart                    // 3
	FieldEnd                      // 4
	FieldUnknown                  // 5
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

type Queue[T any] struct {
	values []T
}

func NewQueue[T any]() *Queue[T] {
	return &Queue[T]{
		values: make([]T, 0),
	}
}

func (s *Queue[T]) Push(item T) {
	s.values = append(s.values, item)
}

func (s *Queue[T]) Pop() (T, error) {
	var zero T
	if len(s.values) == 0 {
		return zero, errors.New("stack is empty")
	}

	item := s.values[0]
	s.values = s.values[1:]

	return item, nil
}

func (s Queue[T]) Len() int {
	return len(s.values)
}

func (s Queue[T]) PeekLast() T {
	return s.values[len(s.values)]
}
