package main

import (
	"fmt"
	"node"
)

func main() {
	node := node.NewNode()
	fmt.Println("Raft node created:", node)
}