package raft_test

import (
	"errors"
	"testing"

	"github.com/arthurgao2003/mini-raft-kv/raft"
)

func TestNewNodeStartsAsFollower(t *testing.T) {
	node, err := raft.NewNode("node1", []raft.NodeID{"node2", "node3"})
	if err != nil {
		t.Fatalf("NewNode returned an error: %v", err)
	}

	state := node.Snapshot()
	if state.Role != raft.Follower {
		t.Fatalf("role = %s, want follower", state.Role)
	}
	if state.CurrentTerm != 0 {
		t.Fatalf("term = %d, want 0", state.CurrentTerm)
	}
	if state.VotedFor != "" {
		t.Fatalf("votedFor = %q, want no vote", state.VotedFor)
	}
	if state.CommitIndex != -1 || state.LastApplied != -1 {
		t.Fatalf(
			"commitIndex/lastApplied = %d/%d, want -1/-1",
			state.CommitIndex,
			state.LastApplied,
		)
	}
}

func TestNewNodeRejectsInvalidMembership(t *testing.T) {
	tests := []struct {
		name    string
		id      raft.NodeID
		peers   []raft.NodeID
		wantErr error
	}{
		{
			name:    "empty node ID",
			id:      "",
			peers:   []raft.NodeID{"node2"},
			wantErr: raft.ErrEmptyNodeID,
		},
		{
			name:    "self listed as peer",
			id:      "node1",
			peers:   []raft.NodeID{"node1"},
			wantErr: raft.ErrInvalidPeer,
		},
		{
			name:    "duplicate peer",
			id:      "node1",
			peers:   []raft.NodeID{"node2", "node2"},
			wantErr: raft.ErrDuplicatePeer,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := raft.NewNode(tt.id, tt.peers)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestElectionTransitions(t *testing.T) {
	node, err := raft.NewNode("node1", []raft.NodeID{"node2", "node3"})
	if err != nil {
		t.Fatalf("NewNode returned an error: %v", err)
	}

	candidate := node.StartElection()
	if candidate.Role != raft.Candidate {
		t.Fatalf("role = %s, want candidate", candidate.Role)
	}
	if candidate.CurrentTerm != 1 {
		t.Fatalf("term = %d, want 1", candidate.CurrentTerm)
	}
	if candidate.VotedFor != "node1" {
		t.Fatalf("votedFor = %q, want node1", candidate.VotedFor)
	}

	leader, err := node.BecomeLeader()
	if err != nil {
		t.Fatalf("BecomeLeader returned an error: %v", err)
	}
	if leader.Role != raft.Leader || leader.LeaderID != "node1" {
		t.Fatalf(
			"role/leaderID = %s/%q, want leader/node1",
			leader.Role,
			leader.LeaderID,
		)
	}

	follower := node.BecomeFollower(2, "node2")
	if follower.Role != raft.Follower {
		t.Fatalf("role = %s, want follower", follower.Role)
	}
	if follower.CurrentTerm != 2 {
		t.Fatalf("term = %d, want 2", follower.CurrentTerm)
	}
	if follower.VotedFor != "" {
		t.Fatalf("votedFor = %q, want cleared vote", follower.VotedFor)
	}
	if follower.LeaderID != "node2" {
		t.Fatalf("leaderID = %q, want node2", follower.LeaderID)
	}
}

func TestStaleTermCannotChangeNodeState(t *testing.T) {
	node, err := raft.NewNode("node1", []raft.NodeID{"node2", "node3"})
	if err != nil {
		t.Fatalf("NewNode returned an error: %v", err)
	}
	node.StartElection()
	if _, err := node.BecomeLeader(); err != nil {
		t.Fatalf("BecomeLeader returned an error: %v", err)
	}

	state := node.BecomeFollower(0, "node2")
	if state.Role != raft.Leader {
		t.Fatalf("stale term changed role to %s", state.Role)
	}
	if state.CurrentTerm != 1 {
		t.Fatalf("stale term changed current term to %d", state.CurrentTerm)
	}
}

func TestFollowerCannotBecomeLeaderDirectly(t *testing.T) {
	node, err := raft.NewNode("node1", []raft.NodeID{"node2", "node3"})
	if err != nil {
		t.Fatalf("NewNode returned an error: %v", err)
	}

	state, err := node.BecomeLeader()
	if !errors.Is(err, raft.ErrInvalidTransition) {
		t.Fatalf("error = %v, want ErrInvalidTransition", err)
	}
	if state.Role != raft.Follower {
		t.Fatalf("failed transition changed role to %s", state.Role)
	}
}
