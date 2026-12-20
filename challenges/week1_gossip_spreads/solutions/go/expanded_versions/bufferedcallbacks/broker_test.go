package bufferedcallbacks

import (
	"sync"
	"testing"
)

func recordingHandler(name string, seen *[]string, mu *sync.Mutex) Handler {
	return func(msg Message) {
		mu.Lock()
		defer mu.Unlock()
		*seen = append(*seen, name+":"+msg.Content)
	}
}

func delivered(seen *[]string, mu *sync.Mutex) []string {
	mu.Lock()
	defer mu.Unlock()
	return append([]string(nil), *seen...)
}

func TestSubscribeReceivesPublish(t *testing.T) {
	b := NewBroker()
	var mu sync.Mutex
	var seen []string

	b.Subscribe(Topic("gossip"), recordingHandler("first", &seen, &mu))
	b.Publish(Message{Topic: Topic("gossip"), Content: "hello"})

	got := delivered(&seen, &mu)
	if len(got) != 1 || got[0] != "first:hello" {
		t.Fatalf("got %v, want [first:hello]", got)
	}
}

func TestMultipleSubscribersOnSameTopic(t *testing.T) {
	b := NewBroker()
	var mu sync.Mutex
	var seen []string

	b.Subscribe(Topic("gossip"), recordingHandler("first", &seen, &mu))
	b.Subscribe(Topic("gossip"), recordingHandler("second", &seen, &mu))
	b.Publish(Message{Topic: Topic("gossip"), Content: "hello"})

	got := delivered(&seen, &mu)
	if len(got) != 2 {
		t.Fatalf("got %v, want two deliveries", got)
	}
	if got[0] != "first:hello" && got[1] != "first:hello" {
		t.Fatalf("got %v, missing first subscriber", got)
	}
	if got[0] != "second:hello" && got[1] != "second:hello" {
		t.Fatalf("got %v, missing second subscriber", got)
	}
}

func TestUnsubscribeStopsDelivery(t *testing.T) {
	b := NewBroker()
	var mu sync.Mutex
	var seen []string

	unsubscribe := b.Subscribe(Topic("gossip"), recordingHandler("first", &seen, &mu))
	b.Publish(Message{Topic: Topic("gossip"), Content: "before"})
	unsubscribe()
	b.Publish(Message{Topic: Topic("gossip"), Content: "after"})
	unsubscribe()

	got := delivered(&seen, &mu)
	if len(got) != 1 || got[0] != "first:before" {
		t.Fatalf("got %v, want [first:before]", got)
	}
}

func TestTopicsAreIndependent(t *testing.T) {
	b := NewBroker()
	var mu sync.Mutex
	var seen []string

	b.Subscribe(Topic("gossip"), recordingHandler("gossip", &seen, &mu))
	b.Subscribe(Topic("work"), recordingHandler("work", &seen, &mu))
	b.Publish(Message{Topic: Topic("gossip"), Content: "hello"})

	got := delivered(&seen, &mu)
	if len(got) != 1 || got[0] != "gossip:hello" {
		t.Fatalf("got %v, want [gossip:hello]", got)
	}
}
