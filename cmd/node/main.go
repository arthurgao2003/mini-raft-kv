package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/arthurgao2003/mini-raft-kv/raft"
)

func main() {
	id := flag.String("id", "", "unique node ID")
	peerList := flag.String("peers", "", "comma-separated peer node IDs")
	flag.Parse()

	peers := parsePeers(*peerList)
	node, err := raft.NewNode(raft.NodeID(*id), peers)
	if err != nil {
		log.Fatal(err)
	}

	state := node.Snapshot()
	fmt.Printf(
		"node %s initialized as %s in term %d with peers %v\n",
		state.ID,
		state.Role,
		state.CurrentTerm,
		state.Peers,
	)
}

func parsePeers(value string) []raft.NodeID {
	if value == "" {
		return nil
	}

	rawPeers := strings.Split(value, ",")
	peers := make([]raft.NodeID, 0, len(rawPeers))
	for _, peer := range rawPeers {
		peers = append(peers, raft.NodeID(strings.TrimSpace(peer)))
	}
	return peers
}
