package main

import (
	"fmt"
	"github.com/DerickT02/raft/node"
)

func main() {
	node := node.NewNode("127.0.0.1", "8080");
	fmt.Println("Raft node created:", node)
}