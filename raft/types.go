package raft

import "fmt"

// NodeID uniquely identifies one member of a Raft cluster.
type NodeID string

// Role is the current Raft role of a node.
type Role uint8

const (
	Follower Role = iota
	Candidate
	Leader
)

func (r Role) String() string {
	switch r {
	case Follower:
		return "follower"
	case Candidate:
		return "candidate"
	case Leader:
		return "leader"
	default:
		return fmt.Sprintf("role(%d)", r)
	}
}

// LogEntry is one replicated state-machine command.
type LogEntry struct {
	Term    uint64
	Command []byte
}

// State is a read-only snapshot of the node state useful to callers and tests.
type State struct {
	ID          NodeID
	Peers       []NodeID
	Role        Role
	CurrentTerm uint64
	VotedFor    NodeID
	LeaderID    NodeID
	Log         []LogEntry
	CommitIndex int
	LastApplied int
}
