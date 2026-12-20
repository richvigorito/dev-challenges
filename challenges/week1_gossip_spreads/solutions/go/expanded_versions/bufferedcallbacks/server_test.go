package bufferedcallbacks

import "testing"

func TestParsePublish(t *testing.T) {
	cmd, err := Parse("PUB English Hello, World")
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if cmd.Action != ActionPublish {
		t.Fatalf("action = %s, want PUB", cmd.Action)
	}
	if cmd.Message.Topic != Topic("english") {
		t.Fatalf("topic = %s, want english", cmd.Message.Topic)
	}
	if cmd.Message.Content != "Hello, World" {
		t.Fatalf("content = %q, want %q", cmd.Message.Content, "Hello, World")
	}
}

func TestParseSubscribeMultipleTopics(t *testing.T) {
	cmd, err := Parse("SUB English, spanish ,ITALIAN")
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if cmd.Action != ActionSubscribe {
		t.Fatalf("action = %s, want SUB", cmd.Action)
	}
	want := []Topic{"english", "spanish", "italian"}
	if len(cmd.Topics) != len(want) {
		t.Fatalf("topics = %v, want %v", cmd.Topics, want)
	}
	for i := range want {
		if cmd.Topics[i] != want[i] {
			t.Fatalf("topic %d = %s, want %s", i, cmd.Topics[i], want[i])
		}
	}
}

func TestParseRejectsMalformedCommands(t *testing.T) {
	inputs := []string{
		"",
		"SUB",
		"SUB ,",
		"PUB",
		"PUB english",
		"NOPE topic message",
	}
	for _, input := range inputs {
		if _, err := Parse(input); err == nil {
			t.Errorf("Parse(%q) succeeded, want error", input)
		}
	}
}
