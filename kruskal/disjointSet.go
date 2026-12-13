package kruskal

import (
	"MazeNGo/controller"
)

type Parent struct {
	Parent controller.Point
	rank   int8
}

type DisjointSet struct {
	Parents map[controller.Point]*Parent
}

func NewDisjointSet() *DisjointSet {
	return &DisjointSet{
		Parents: make(map[controller.Point]*Parent),
	}
}

func (ds *DisjointSet) Add(p controller.Point) {
	if _, exists := ds.Parents[p]; !exists {
		ds.Parents[p] = &Parent{
			Parent: p,
			rank:   0,
		}
	}
}

func (ds *DisjointSet) find(p controller.Point) controller.Point {
	node := ds.Parents[p]
	if node.Parent != p {
		node.Parent = ds.find(node.Parent) // path compression
	}
	return node.Parent
}

func (ds *DisjointSet) Union(p1, p2 controller.Point) bool {
	root1 := ds.find(p1)
	root2 := ds.find(p2)

	if root1 == root2 {
		return false
	}

	n1 := ds.Parents[root1]
	n2 := ds.Parents[root2]

	if n1.rank > n2.rank {
		n2.Parent = root1
	} else if n1.rank < n2.rank {
		n1.Parent = root2
	} else {
		n2.Parent = root1
		n1.rank++
	}

	return true
}
