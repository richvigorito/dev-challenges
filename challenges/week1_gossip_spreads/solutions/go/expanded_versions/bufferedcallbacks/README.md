# Buffered Callbacks — expanded version

This is the first expanded version of the Week 1 pub/sub solution. It keeps the TCP shape of the main `broadcast/` solution but changes the subscription contract so the Go topics have a real job: function types, defined types, buffered delivery, and a named unsubscribe closure.

It is not the simplest answer to the challenge. It is a study variant.

## Architecture

```text
pub --TCP--> server --Publish()--> Broker --Handler()--> ClientSession.queue
                                                          |
                                                          +--writer goroutine--> JSON line --> sub
```

### Broker

The broker is pure in-memory code with no sockets and no queues:

- `Topic` is a defined string type used directly as a map key.
- `Message{Topic, Content}` is the unit of publication.
- `Handler func(Message)` is the callback contract.
- `SubscriptionID` is a defined integer type.
- `Unsubscribe func()` is a closure returned by `Subscribe`.

The registry is `map[Topic]map[SubscriptionID]Handler` behind an `RWMutex`. `Subscribe` allocates the next ID under the write lock and returns a closure that removes exactly that handler; when the last handler for a topic leaves, the empty topic map is deleted too. `Publish` copies the current handlers under the read lock, releases the lock, then invokes the copies. A handler can therefore still run just after unsubscribe, which is why the session ignores messages after it is closed.

### TCP adapter

`cmd/server` is the composition root. It owns the listener and creates one `ClientSession` per accepted connection. Clients send newline-delimited commands:

```text
SUB english,spanish
PUB english Hello
```

`SUB` topics are comma-separated, lowercased, and additive: a repeated `SUB` registers only topics the connection is not already tracking. `PUB` carries the message content as the remainder of the line, so phrase keys like `How are you?` work. Malformed commands are logged and skipped; there is no ack.

For `PUB`, the server calls `Broker.Publish`. For `SUB`, it starts the session writer and registers one broker handler per requested topic. Each handler enqueues into that connection's queue. `session.Close` runs all the unsubscribe closures and closes the socket.

### Per-connection buffer

Each `ClientSession` owns a bounded `chan Message` with capacity 16 and one writer goroutine. `Publish` never writes to a socket; it only calls handlers that try to enqueue. If the queue is full, the newest message is dropped. The writer drains the queue sequentially, so order is preserved per subscriber, not across subscribers.

### Wire format

The server writes one JSON object per line:

```json
{"topic":"english","content":"Hello"}
```

Plain text was too lossy: the subscriber needs both the source topic and the phrase key to pick a translation block. JSON also keeps the framing simple because messages still cannot contain a newline.

### Clients and config model

`cmd/pub` reads stdin and sends `PUB <topic> <line>`. By default it publishes to `english`. With `-config`, it publishes every phrase in the config's first translation block under the config's own topic.

`cmd/sub` loads a translation config and subscribes to the config's `translations[].source` values, not to its target `topic`. For example, the Italian config has `topic: "italian"` but subscribes to `english,spanish`. When a JSON message arrives, the subscriber uses the delivered topic to choose a translation block, then looks up the phrase.

`internal/handlers` owns this client-side domain logic:

- `TranslationSubscription` maps the JSON config.
- `Language` is a defined string type. It is deliberately not `iota`: these values appear in JSON configs and on the wire, where explicit strings are stable.
- `Translator` builds a normalized phrase map per source language.
- `normalizePhrase` lowercases and removes punctuation and whitespace, so `I don't understand`, `i dont understand`, and `I don’t understand` all match.
- `LineHandler func([]byte)` is the named function type for client-side line processing, and `WithLogging` is the logging decorator.

## Translation topology

Despite their similarities, English is not a Romance language. It is Germanic and much closer to Dutch than to Italian, Spanish, French, Portuguese, Latin, or Romanian. That is why the interesting publisher config is Dutch → English.

`english.translation.sub.json` has `topic: "english"` and a Dutch source block. Publishing with it emits English phrases onto the `english` topic:

```bash
go run ./expanded_versions/bufferedcallbacks/cmd/pub \
  -config expanded_versions/bufferedcallbacks/configs/translation_topics/english.translation.sub.json \
  -sleep 1000
```

```text
SEND-> topic english, msg: Nice to meet you
SEND-> topic english, msg: Please
SEND-> topic english, msg: Thank you
SEND-> topic english, msg: Good morning
SEND-> topic english, msg: Good night
SEND-> topic english, msg: You're welcome
SEND-> topic english, msg: Hello
SEND-> topic english, msg: Help
SEND-> topic english, msg: How are you?
SEND-> topic english, msg: What is your name?
SEND-> topic english, msg: How much does it cost?
SEND-> topic english, msg: I don't understand
SEND-> topic english, msg: My name is
SEND-> topic english, msg: I love you
SEND-> topic english, msg: Yes
SEND-> topic english, msg: Can you repeat that?
SEND-> topic english, msg: No
SEND-> topic english, msg: Excuse me
SEND-> topic english, msg: Sorry
SEND-> topic english, msg: See you later
SEND-> topic english, msg: Goodbye
SEND-> topic english, msg: Goodbye Goodbye
SEND-> topic english, msg: Where is the bathroom?
```

Every Romance listener that lists `english` as a source receives those messages and translates them into its own target language.

### Listener: Italian

```bash
go run ./expanded_versions/bufferedcallbacks/cmd/sub \
  -config expanded_versions/bufferedcallbacks/configs/translation_topics/italian.translations.sub.json
```

```text
Subscribing to: english,spanish
Nice to meet you (english) -> Piacere di conoscerti
Please (english) -> Per favore
Thank you (english) -> Grazie
You're welcome (english) -> Prego
Hello (english) -> Ciao
I don't understand (english) -> Non capisco
Goodbye Goodbye (english) -> Ciao Ciao
Where is the bathroom? (english) -> Dov'è il bagno?
```

### Listener: Latin

```bash
go run ./expanded_versions/bufferedcallbacks/cmd/sub \
  -config expanded_versions/bufferedcallbacks/configs/translation_topics/latin.translations.sub.json
```

```text
Subscribing to: english,italian
Nice to meet you (english) -> Te convenire gaudeo
Please (english) -> Quaeso
Thank you (english) -> Gratias tibi ago
You're welcome (english) -> Gratum
Hello (english) -> Salve
I don't understand (english) -> Non intellego
Goodbye Goodbye (english) -> Vale Vale
Where is the bathroom? (english) -> Ubi est latrina?
```

### Config inventory

| Config | Target topic | Source topics |
| --- | --- | --- |
| `english.translation.sub.json` | `english` | Dutch |
| `french.translations.sub.json` | `french` | `english` |
| `italian.translations.sub.json` | `italian` | `english`, `spanish` |
| `spanish.translations.sub.json` | `spanish` | `english`, `italian` |
| `portuguese.translations.sub.json` | `portuguese` | `english`, `spanish` |
| `latin.translations.sub.json` | `latin` | `english`, `italian` |
| `romanian.translations.sub.json` | `romanian` | `english`, `italian`, `spanish` |

## Run

From `challenges/week1_gossip_spreads/solutions/go`:

```bash
go run ./expanded_versions/bufferedcallbacks/cmd/server
```

Then start one or more subscribers with `-config`, then publish either manually:

```bash
go run ./expanded_versions/bufferedcallbacks/cmd/pub -topic english
```

or from a config as shown above. Add `-port 8899` to the server, publisher, and subscribers to use a different port. Add `-verbose` to a subscriber to see `WithLogging` wrap the line handler.

Restart clients after changing configs. Restart the server after changing Go code.

## Verification

```bash
go test ./...
go vet ./...
```
