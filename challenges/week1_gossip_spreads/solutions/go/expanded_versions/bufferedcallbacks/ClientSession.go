package bufferedcallbacks

import (
	"encoding/json"
	"log"
	"net"
	"sync"
)

type ClientSession struct {
	Conn     net.Conn
	cleanups []func()
	topics   map[Topic]struct{}
	queue    chan Message
	done     chan struct{}
	writer   sync.Once
	closer   sync.Once
}

func NewClientSession(conn net.Conn) *ClientSession {
	return &ClientSession{
		Conn:   conn,
		topics: make(map[Topic]struct{}),
		queue:  make(chan Message, 16),
		done:   make(chan struct{}),
	}
}

func (s *ClientSession) OnClose(fn func()) {
	s.cleanups = append(s.cleanups, fn)
}

func (s *ClientSession) TrackTopic(topic Topic) bool {
	if _, exists := s.topics[topic]; exists {
		return false
	}
	s.topics[topic] = struct{}{}
	return true
}

func (s *ClientSession) StartWriter() {
	s.writer.Do(func() {
		go func() {
			for {
				select {
				case msg := <-s.queue:
					if !s.write(msg) {
						return
					}
				case <-s.done:
					for {
						select {
						case msg := <-s.queue:
							if !s.write(msg) {
								return
							}
						default:
							return
						}
					}
				}
			}
		}()
	})
}

func (s *ClientSession) write(msg Message) bool {
	payload, err := json.Marshal(msg)
	if err != nil {
		log.Printf("Error marshaling message for %s: %v", s.Conn.RemoteAddr(), err)
		return false
	}
	payload = append(payload, '\n')
	if _, err := s.Conn.Write(payload); err != nil {
		log.Printf("Error writing to %s: %v", s.Conn.RemoteAddr(), err)
		return false
	}
	return true
}

func (s *ClientSession) Deliver(msg Message) {
	select {
	case <-s.done:
		return
	default:
	}

	select {
	case s.queue <- msg:
	default:
		log.Printf("Dropping message for %s: queue full", s.Conn.RemoteAddr())
	}
}

func (s *ClientSession) Close() {
	s.closer.Do(func() {
		close(s.done)
		for _, fn := range s.cleanups {
			fn()
		}
		s.Conn.Close()
	})
}

type CommandHandler func(session *ClientSession, cmd Command) error
