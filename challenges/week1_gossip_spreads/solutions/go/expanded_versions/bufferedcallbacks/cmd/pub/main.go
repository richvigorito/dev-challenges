package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	bufferedcallbacks "github.com/richvigorito/dev-challenges/challenges/week1_gossip_spreads/solutions/go/expanded_versions/bufferedcallbacks"
	handlers "github.com/richvigorito/dev-challenges/challenges/week1_gossip_spreads/solutions/go/expanded_versions/bufferedcallbacks/internal/handlers"
)

func main() {
	conf := flag.String("config", "", "publish all phrases from a translation config")
	port := flag.Int("port", bufferedcallbacks.DefaultPort, "server port")
	sleep := flag.Int("sleep", 0, "milliseconds to sleep between config messages")
	topic := flag.String("topic", "english", "topic to publish to")
	flag.Parse()

	addr := net.JoinHostPort(bufferedcallbacks.DefaultHost, strconv.Itoa(*port))
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Println("Error connecting to server:", err)
		os.Exit(1)
	}
	defer conn.Close()

	writer := bufio.NewWriter(conn)

	if *conf != "" {
		translations, err := handlers.LoadTranslationSubscription(*conf)
		if err != nil {
			fmt.Println("error loading config file:", err)
			return
		}
		phrases := translations.Translations[0].Phrases
		keys := make([]string, 0, len(phrases))
		for key := range phrases {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {

			fmt.Printf("SEND-> topic %v, msg: %v\n", translations.Topic.String(), phrases[key])
			time.Sleep(time.Duration(*sleep) * time.Millisecond)
			if _, err := fmt.Fprintf(writer, "PUB %s %s\n", translations.Topic.String(), phrases[key]); err != nil {
				fmt.Println("Error sending message:", err)
				return
			}
			if err := writer.Flush(); err != nil {
				fmt.Println("Error flushing message:", err)
				return
			}
		}
		return
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if _, err := fmt.Fprintf(writer, "PUB %s %s\n", *topic, line); err != nil {
			fmt.Println("Error sending message:", err)
			return
		}
		if err := writer.Flush(); err != nil {
			fmt.Println("Error flushing message:", err)
			return
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err)
	}
}
