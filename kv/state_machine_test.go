package kv_test

import (
	"testing"

	"github.com/arthurgao2003/mini-raft-kv/kv"
)

func TestStateMachinePutAndDelete(t *testing.T) {
	stateMachine := kv.NewStateMachine()

	if err := stateMachine.Apply(kv.Command{
		Operation: kv.Put,
		Key:       "model_version",
		Value:     "v2",
	}); err != nil {
		t.Fatalf("put failed: %v", err)
	}

	value, ok := stateMachine.Get("model_version")
	if !ok || value != "v2" {
		t.Fatalf("Get returned %q/%t, want v2/true", value, ok)
	}

	if err := stateMachine.Apply(kv.Command{
		Operation: kv.Delete,
		Key:       "model_version",
	}); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	if _, ok := stateMachine.Get("model_version"); ok {
		t.Fatal("deleted key is still present")
	}
}
