# mini-raft-kv

A small Raft-backed key-value store built from scratch in Go. The project is a
learning implementation, not a production consensus library.

## MVP

Three local nodes must:

1. elect exactly one leader;
2. replicate `PUT` and `DELETE` commands through a majority;
3. preserve committed values when the leader is killed;
4. elect a replacement leader;
5. catch up a restarted node.

Reads will initially be served only by the leader.

## Current status: Day 1

- [x] Go module and package structure
- [x] Raft node state definitions
- [x] In-memory deterministic KV state machine
- [x] Unit tests that specify the required state invariants
- [ ] Implement `StartElection`
- [ ] Implement `BecomeFollower`
- [ ] Implement `BecomeLeader`
- [ ] Election timer and `RequestVote` RPC
- [ ] Heartbeats and `AppendEntries` RPC
- [ ] Majority commit and state-machine application
- [ ] Three-node failure demonstration

## Day 1 student task

Implement the three `TODO(student)` methods in `raft/node.go`. Work in this
order:

1. `StartElection`
2. `BecomeLeader`
3. `BecomeFollower`

The public method comments and tests define the expected behavior. Protect
shared state with the node mutex, and use `stateLocked` when the write lock is
already held.

Run the focused tests while working:

```bash
go test ./raft -run TestElectionTransitions -v
go test ./raft -run TestStaleTermCannotChangeNodeState -v
go test ./raft -run TestFollowerCannotBecomeLeaderDirectly -v
```

## Run

```bash
go test ./...
go run ./cmd/node -id node1 -peers node2,node3
```

## Non-goals for the first version

- disk persistence;
- snapshots and log compaction;
- dynamic membership changes;
- Kubernetes deployment;
- a web UI;
- production-grade linearizability proofs.
