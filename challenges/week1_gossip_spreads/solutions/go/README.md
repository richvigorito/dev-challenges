# Pub/Sub System — Go (TCP)

This directory contains progressive solutions to Dev Challenge 003. Start with `broadcast/`: it is the actual Week 1 challenge solution. The directories under `expanded_versions/` are deliberate rewrites for studying Go design topics.

| Path | Purpose |
| --- | --- |
| [`broadcast/`](broadcast/) | Main challenge solution. One process hosts the listener and broadcasts every typed line to all connected subscribers. |
| [`expanded_versions/bufferedcallbacks/`](expanded_versions/bufferedcallbacks/) | Topic-based pub/sub with a function-valued broker handler, one bounded queue and writer goroutine per connection, and config-driven translators. |
| `expanded_versions/channeldispatch/` | Planned third variant. Same domain, but subscriptions are channels instead of callbacks. |

## Broadcast — main challenge solution

`broadcast/cmd/pub` starts the TCP listener on port 8888 in a goroutine, then reads lines from stdin and sends each line to every connected subscriber. `broadcast/cmd/sub` dials that listener and prints whatever it receives.

There are no topics, acknowledgements, or application-level framing. A subscriber is just an open TCP connection, and a message is just the bytes written by the publisher. That simplicity is the point: it is the smallest solution that satisfies the challenge.

### Run

From `challenges/week1_gossip_spreads/solutions/go`:

```bash
go run ./broadcast/cmd/pub
```

In one or more other shells:

```bash
go run ./broadcast/cmd/sub
```

Type messages into the publisher shell. Every subscriber shell should receive each message.

See [`broadcast/README.md`](broadcast/README.md) for the original solution link.

## Expanded versions

The expanded variants keep the TCP shape but change the subscription contract so the Go topics have a real job:

- function types for handlers, unsubscribe closures, and line handlers;
- defined types for topics, subscription IDs, messages, and languages;
- buffered delivery with an explicit overflow policy;
- config-driven translation clients that demonstrate fan-out to multiple listeners.

Start with the [`bufferedcallbacks` architecture](expanded_versions/bufferedcallbacks/README.md).
