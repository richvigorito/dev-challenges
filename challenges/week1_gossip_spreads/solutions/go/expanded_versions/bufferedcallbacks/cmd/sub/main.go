package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	bufferedcallbacks "github.com/richvigorito/dev-challenges/challenges/week1_gossip_spreads/solutions/go/expanded_versions/bufferedcallbacks"
	handlers "github.com/richvigorito/dev-challenges/challenges/week1_gossip_spreads/solutions/go/expanded_versions/bufferedcallbacks/internal/handlers"
)

func main() {
	conf := flag.String("config", "", "translation config for this subscriber")
	port := flag.Int("port", bufferedcallbacks.DefaultPort, "server port")
	verbose := flag.Bool("verbose", false, "log each incoming line")
	flag.Parse()

	if *conf == "" {
		fmt.Println("config required")
		flag.Usage()
		os.Exit(1)
	}

	translations, err := handlers.LoadTranslationSubscription(*conf)
	if err != nil {
		fmt.Println("error loading config file:", err)
		os.Exit(1)
	}

	translator := handlers.NewTranslator(translations)
	sources := translations.SourceLanguages()
	topics := make([]string, 0, len(sources))
	for _, source := range sources {
		topics = append(topics, source.String())
	}
	fmt.Printf("Subscribing to: %s\n", strings.Join(topics, ","))

	addr := net.JoinHostPort(bufferedcallbacks.DefaultHost, strconv.Itoa(*port))
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Println("Error connecting to server:", err)
		os.Exit(1)
	}
	defer conn.Close()

	if _, err := fmt.Fprintf(conn, "SUB %s\n", strings.Join(topics, ",")); err != nil {
		fmt.Println("Error subscribing:", err)
		return
	}

	handler := handlers.LineHandler(func(line []byte) {
		var msg bufferedcallbacks.Message
		if err := json.Unmarshal(line, &msg); err != nil {
			fmt.Printf("invalid message: %s\n", string(line))
			return
		}

		translation, ok := translator.Translate(handlers.Language(msg.Topic), msg.Content)
		if !ok {
			fmt.Printf("%s (%s) -> translation not found\n", msg.Content, msg.Topic)
			return
		}
		fmt.Printf("%s (%s) -> %s\n", msg.Content, msg.Topic, translation)
	})
	if *verbose {
		handler = handlers.WithLogging(handler)
	}

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		handler.HandleLine(scanner.Bytes())
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading messages:", err)
	}
}
