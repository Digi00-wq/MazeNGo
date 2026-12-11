package kruskal

import (
	"MazeNGo/controller"
)

type Parent struct {
	Parent *controller.Point
	rank   int8
}

type DisjointSet struct {
	Parents map[controller.Point]Parent
}

func NewDisjointSet() *DisjointSet {
	return &DisjointSet{make(map[controller.Point]Parent)}
}

func (ds *DisjointSet) Add(p controller.Point) {
	ds.Parents[p] = Parent{&p, 0}
}

func (ds *DisjointSet) findParent(p controller.Point) *Parent {
	node := ds.Parents[p]
	if node.Parent.X != p.X && node.Parent.Y != p.Y {
		node.Parent = ds.findParent(*node.Parent).Parent
	}

	return &node
}

func (ds *DisjointSet) Union(p1 controller.Point, p2 controller.Point) bool {
	root1 := ds.findParent(p1)
	root2 := ds.findParent(p2)

	if root1.Parent.X == root2.Parent.X && root1.Parent.Y == root2.Parent.Y {
		return false
	}

	if root1.rank > root2.rank {
		*root2.Parent = *root1.Parent
	} else if root1.rank < root2.rank {
		*root1.Parent = *root2.Parent
	} else {
		*root2.Parent = *root1.Parent
		root1.rank++
	}

	return true
}
