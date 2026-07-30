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
- [x] Raft node state and role transitions
- [x] In-memory deterministic KV state machine
- [x] Unit tests for state invariants
- [ ] Election timer and `RequestVote` RPC
- [ ] Heartbeats and `AppendEntries` RPC
- [ ] Majority commit and state-machine application
- [ ] Three-node failure demonstration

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
