package bufferedcallbacks

import "sync"

type Topic string

func (t Topic) String() string {
	return string(t)
}

type SubscriptionID int64

type Unsubscribe func()

type Message struct {
	Topic   Topic  `json:"topic"`
	Content string `json:"content"`
}

type Handler func(msg Message)

type Broker struct {
	mu        sync.RWMutex
	topics    map[Topic]map[SubscriptionID]Handler
	nextSubID SubscriptionID
}

func NewBroker() *Broker {
	return &Broker{
		topics: make(map[Topic]map[SubscriptionID]Handler),
	}
}

func (b *Broker) Subscribe(topic Topic, handler Handler) Unsubscribe {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, ok := b.topics[topic]; !ok {
		b.topics[topic] = make(map[SubscriptionID]Handler)
	}

	subID := b.nextSubID
	b.nextSubID++
	b.topics[topic][subID] = handler

	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()

		subscribers, ok := b.topics[topic]
		if !ok {
			return
		}
		delete(subscribers, subID)
		if len(subscribers) == 0 {
			delete(b.topics, topic)
		}
	}
}

func (b *Broker) Publish(msg Message) {
	b.mu.RLock()
	handlers := make([]Handler, 0, len(b.topics[msg.Topic]))
	for _, handler := range b.topics[msg.Topic] {
		handlers = append(handlers, handler)
	}
	b.mu.RUnlock()

	for _, handler := range handlers {
		handler(msg)
	}
}
