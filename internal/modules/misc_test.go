package modules

import (
	"testing"

	"github.com/shamilhabeebnelli/go-gram/gogram"
)

func TestTopicOf(t *testing.T) {
	if topicOf(&gogram.Message{}) != 0 {
		t.Fatal("no raw object means no topic")
	}
	plain := gogram.TL("message", "reply_to", gogram.TL("messageReplyHeader", "reply_to_msg_id", 5))
	if topicOf(&gogram.Message{Raw: plain}) != 0 {
		t.Fatal("a normal reply is not a topic")
	}
	general := gogram.TL("message", "reply_to", gogram.TL("messageReplyHeader", "forum_topic", true))
	if topicOf(&gogram.Message{Raw: general}) != 1 {
		t.Fatal("General is topic 1")
	}
	inTopic := gogram.TL("message", "reply_to", gogram.TL("messageReplyHeader", "forum_topic", true, "reply_to_msg_id", 9, "reply_to_top_id", 7))
	if topicOf(&gogram.Message{Raw: inTopic}) != 7 {
		t.Fatal("top id wins")
	}
}

func TestPickRun(t *testing.T) {
	for i := 0; i < 20; i++ {
		if pickRun(i) == "" {
			t.Fatal("empty run string")
		}
	}
}
