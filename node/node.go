package node


type Node struct {
	ID string
	Address string
	Port string
	State string
	Term int
	CommitIndex int
	LastApplied int
}

func NewNode(id string, address string, port string) Node {
	return Node{
		ID: id,
		Address: address,
		Port: port,
		State: "follower",
		Term: 0,
		CommitIndex: 0,
		LastApplied: 0,
	}
}