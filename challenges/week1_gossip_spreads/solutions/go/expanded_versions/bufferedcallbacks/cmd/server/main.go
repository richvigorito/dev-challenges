package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"net"

	bufferedcallbacks "github.com/richvigorito/dev-challenges/challenges/week1_gossip_spreads/solutions/go/expanded_versions/bufferedcallbacks"
)

func newCommandRouter(broker *bufferedcallbacks.Broker) map[bufferedcallbacks.Action]bufferedcallbacks.CommandHandler {
	return map[bufferedcallbacks.Action]bufferedcallbacks.CommandHandler{
		bufferedcallbacks.ActionPublish: func(session *bufferedcallbacks.ClientSession, cmd bufferedcallbacks.Command) error {
			broker.Publish(cmd.Message)
			return nil
		},
		bufferedcallbacks.ActionSubscribe: func(session *bufferedcallbacks.ClientSession, cmd bufferedcallbacks.Command) error {
			session.StartWriter()
			for _, t := range cmd.Topics {
				if !session.TrackTopic(t) {
					continue
				}
				unsubscribe := broker.Subscribe(t, func(incoming bufferedcallbacks.Message) {
					session.Deliver(incoming)
				})
				session.OnClose(unsubscribe)
			}
			return nil
		},
	}
}

func main() {
	port := flag.Int("port", bufferedcallbacks.DefaultPort, "port to listen on")
	flag.Parse()

	broker := bufferedcallbacks.NewBroker()
	handlers := newCommandRouter(broker)

	server, err := bufferedcallbacks.NewServer(bufferedcallbacks.DefaultHost, *port, broker)
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer server.Listener.Close()

	fmt.Printf("Server listening on %s:%d\n", bufferedcallbacks.DefaultHost, *port)

	for {
		conn, err := server.Listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}
		go handleConnection(conn, handlers)
	}
}

func handleConnection(conn net.Conn, handlers map[bufferedcallbacks.Action]bufferedcallbacks.CommandHandler) {
	session := bufferedcallbacks.NewClientSession(conn)
	defer session.Close()

	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err != io.EOF {
				log.Printf("Error reading from %s: %v", conn.RemoteAddr(), err)
			}
			return
		}

		command, err := bufferedcallbacks.Parse(line)
		if err != nil {
			log.Printf("Error parsing command from %s: %v", conn.RemoteAddr(), err)
			continue
		}

		handler, ok := handlers[command.Action]
		if !ok {
			log.Printf("Unknown action from %s: %s", conn.RemoteAddr(), command.Action)
			continue
		}

		if err := handler(session, command); err != nil {
			log.Printf("Handler error for %s: %v", conn.RemoteAddr(), err)
			return
		}
	}
}
