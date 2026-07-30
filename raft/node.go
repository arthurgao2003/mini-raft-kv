package raft

import (
	"errors"
	"fmt"
	"sync"
)

var (
	ErrEmptyNodeID       = errors.New("node ID must not be empty")
	ErrInvalidPeer       = errors.New("peer ID must not be empty or equal to node ID")
	ErrDuplicatePeer     = errors.New("peer IDs must be unique")
	ErrInvalidTransition = errors.New("invalid Raft role transition")
)

// Node contains the durable and volatile state described by the Raft paper.
//
// Day 1 deliberately excludes timers, RPCs, persistence, and goroutines. Those
// mechanisms will operate on this state model in later milestones.
type Node struct {
	mu sync.RWMutex

	id    NodeID
	peers []NodeID

	role        Role
	currentTerm uint64
	votedFor    NodeID
	leaderID    NodeID

	log         []LogEntry
	commitIndex int
	lastApplied int
}

// NewNode creates a node in the initial Raft follower state.
func NewNode(id NodeID, peers []NodeID) (*Node, error) {
	if id == "" {
		return nil, ErrEmptyNodeID
	}

	peerSet := make(map[NodeID]struct{}, len(peers))
	peerCopy := make([]NodeID, len(peers))
	for i, peer := range peers {
		if peer == "" || peer == id {
			return nil, fmt.Errorf("%w: %q", ErrInvalidPeer, peer)
		}
		if _, exists := peerSet[peer]; exists {
			return nil, fmt.Errorf("%w: %q", ErrDuplicatePeer, peer)
		}
		peerSet[peer] = struct{}{}
		peerCopy[i] = peer
	}

	return &Node{
		id:          id,
		peers:       peerCopy,
		role:        Follower,
		commitIndex: -1,
		lastApplied: -1,
	}, nil
}

// Snapshot returns a defensive copy of the node's current state.
func (n *Node) Snapshot() State {
	n.mu.RLock()
	defer n.mu.RUnlock()

	peers := append([]NodeID(nil), n.peers...)
	logEntries := make([]LogEntry, len(n.log))
	for i, entry := range n.log {
		logEntries[i] = LogEntry{
			Term:    entry.Term,
			Command: append([]byte(nil), entry.Command...),
		}
	}

	return State{
		ID:          n.id,
		Peers:       peers,
		Role:        n.role,
		CurrentTerm: n.currentTerm,
		VotedFor:    n.votedFor,
		LeaderID:    n.leaderID,
		Log:         logEntries,
		CommitIndex: n.commitIndex,
		LastApplied: n.lastApplied,
	}
}

// StartElection begins a new term and records the candidate's vote for itself.
// Vote RPCs and election results are intentionally left for Day 2.
func (n *Node) StartElection() State {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.currentTerm++
	n.role = Candidate
	n.votedFor = n.id
	n.leaderID = ""

	return n.stateLocked()
}

// BecomeFollower moves the node to a newer term or recognizes a leader in the
// current term. A stale term is ignored.
func (n *Node) BecomeFollower(term uint64, leaderID NodeID) State {
	n.mu.Lock()
	defer n.mu.Unlock()

	if term < n.currentTerm {
		return n.stateLocked()
	}
	if term > n.currentTerm {
		n.currentTerm = term
		n.votedFor = ""
	}

	n.role = Follower
	n.leaderID = leaderID
	return n.stateLocked()
}

// BecomeLeader completes an election won by this candidate.
func (n *Node) BecomeLeader() (State, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.role != Candidate {
		return n.stateLocked(), fmt.Errorf(
			"%w: %s cannot become leader",
			ErrInvalidTransition,
			n.role,
		)
	}

	n.role = Leader
	n.leaderID = n.id
	return n.stateLocked(), nil
}

func (n *Node) stateLocked() State {
	peers := append([]NodeID(nil), n.peers...)
	logEntries := make([]LogEntry, len(n.log))
	for i, entry := range n.log {
		logEntries[i] = LogEntry{
			Term:    entry.Term,
			Command: append([]byte(nil), entry.Command...),
		}
	}

	return State{
		ID:          n.id,
		Peers:       peers,
		Role:        n.role,
		CurrentTerm: n.currentTerm,
		VotedFor:    n.votedFor,
		LeaderID:    n.leaderID,
		Log:         logEntries,
		CommitIndex: n.commitIndex,
		LastApplied: n.lastApplied,
	}
}
