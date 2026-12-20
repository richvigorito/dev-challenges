package bufferedcallbacks

import (
	"bufio"
	"encoding/json"
	"net"
	"testing"
)

func TestClientSessionWriteSendsJSONLine(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	session := NewClientSession(server)
	received := make(chan []byte, 1)
	go func() {
		scanner := bufio.NewScanner(client)
		if scanner.Scan() {
			received <- append([]byte(nil), scanner.Bytes()...)
			return
		}
		received <- nil
	}()

	if !session.write(Message{Topic: Topic("english"), Content: "hi"}) {
		t.Fatal("write returned false")
	}

	line := <-received
	var msg Message
	if err := json.Unmarshal(line, &msg); err != nil {
		t.Fatalf("invalid JSON line %q: %v", line, err)
	}
	if msg.Topic != Topic("english") || msg.Content != "hi" {
		t.Fatalf("message = %+v, want english/hi", msg)
	}
}

func TestClientSessionDeliverAfterCloseDoesNotQueue(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	session := NewClientSession(server)
	session.Close()
	session.Deliver(Message{Topic: Topic("english"), Content: "hi"})

	if len(session.queue) != 0 {
		t.Fatalf("queue length = %d, want 0", len(session.queue))
	}
}
