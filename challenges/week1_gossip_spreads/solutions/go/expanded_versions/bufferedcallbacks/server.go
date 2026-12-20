package bufferedcallbacks

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

const (
	DefaultHost = "localhost"
	DefaultPort = 8888
)

type Action struct {
	slug string
}

var (
	ActionUnknown   = Action{""}
	ActionPublish   = Action{"PUB"}
	ActionSubscribe = Action{"SUB"}
)

func (a Action) String() string {
	return string(a.slug)
}

type Command struct {
	Action  Action
	Message Message
	Topics  []Topic
}

type Server struct {
	Listener net.Listener
	Broker   *Broker
}

func NewServer(host string, port int, broker *Broker) (*Server, error) {
	listenAddress := net.JoinHostPort(host, strconv.Itoa(port))
	ln, err := net.Listen("tcp", listenAddress)
	if err != nil {
		return nil, fmt.Errorf("listen on %s: %w", listenAddress, err)
	}
	return &Server{
		Listener: ln,
		Broker:   broker,
	}, nil
}

func Parse(raw string) (Command, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return Command{}, errors.New("empty command")
	}

	parts := strings.SplitN(cleaned, " ", 2)
	action := strings.ToUpper(parts[0])

	switch action {
	case "PUB":
		if len(parts) != 2 {
			return Command{}, errors.New("PUB requires a topic and a message")
		}
		messageParts := strings.SplitN(parts[1], " ", 2)
		if len(messageParts) != 2 {
			return Command{}, errors.New("PUB requires a topic and a message")
		}
		topic := Topic(strings.ToLower(strings.TrimSpace(messageParts[0])))
		content := strings.TrimSpace(messageParts[1])
		if topic == "" || content == "" {
			return Command{}, errors.New("PUB requires a non-empty topic and message")
		}
		return Command{
			Action: ActionPublish,
			Message: Message{
				Topic:   topic,
				Content: content,
			},
		}, nil

	case "SUB":
		if len(parts) != 2 {
			return Command{}, errors.New("SUB requires one or more topics")
		}
		var topics []Topic
		for _, rawTopic := range strings.Split(parts[1], ",") {
			name := strings.ToLower(strings.TrimSpace(rawTopic))
			if name == "" {
				continue
			}
			topics = append(topics, Topic(name))
		}
		if len(topics) == 0 {
			return Command{}, errors.New("SUB requires at least one topic")
		}
		return Command{
			Action: ActionSubscribe,
			Topics: topics,
		}, nil

	default:
		return Command{}, fmt.Errorf("unknown command: %s", action)
	}
}
