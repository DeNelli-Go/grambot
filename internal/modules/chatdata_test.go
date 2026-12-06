package modules

import (
	"errors"
	"testing"

	"denelli.in/gogram/gogram"
)

func TestPurgeIDs(t *testing.T) {
	ch := purgeIDs(10, 10)
	if len(ch) != 1 || len(ch[0]) != 1 || ch[0][0] != 10 {
		t.Fatalf("single: %v", ch)
	}
	ch = purgeIDs(1, 250)
	if len(ch) != 3 || len(ch[0]) != 100 || len(ch[2]) != 50 || ch[2][49] != 250 {
		t.Fatalf("chunks: %d", len(ch))
	}
}

func TestReplyTargetID(t *testing.T) {
	cases := []struct {
		name    string
		id      int
		replyTo int
		wantID  int
		wantOK  bool
	}{
		{"no reply", 10, 0, 0, false},
		{"negative reply id", 10, -3, 0, false},
		{"reply to the command itself", 10, 10, 0, false},
		{"reply id after the command", 10, 12, 0, false},
		{"valid reply", 10, 4, 4, true},
		{"adjacent messages", 2, 1, 1, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := &gogram.Message{ID: tc.id, ReplyToMessageID: tc.replyTo}
			got, ok := replyTargetID(m)
			if ok != tc.wantOK {
				t.Fatalf("replyTargetID(ID=%d, ReplyTo=%d) ok = %v, want %v", tc.id, tc.replyTo, ok, tc.wantOK)
			}
			if got != tc.wantID {
				t.Fatalf("replyTargetID(ID=%d, ReplyTo=%d) id = %d, want %d", tc.id, tc.replyTo, got, tc.wantID)
			}
		})
	}
}

func TestDeleteForbidden(t *testing.T) {
	if deleteForbidden(nil) {
		t.Fatal("nil error must not match")
	}
	if !deleteForbidden(errors.New("telegram rpc error 403: MESSAGE_DELETE_FORBIDDEN")) {
		t.Fatal("the 403 must match")
	}
	if deleteForbidden(errors.New("telegram rpc error 400: MESSAGE_ID_INVALID")) {
		t.Fatal("other errors must not match")
	}
}

