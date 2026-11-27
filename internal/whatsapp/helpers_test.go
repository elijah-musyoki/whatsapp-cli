package whatsapp

import (
	"testing"

	waE2E "go.mau.fi/whatsmeow/proto/waE2E"
)

func TestExtractTextContentReadsEditedMessage(t *testing.T) {
	msg := &waE2E.Message{
		ProtocolMessage: &waE2E.ProtocolMessage{
			EditedMessage: &waE2E.Message{
				ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: protoString("full reply")},
			},
		},
	}

	if got := extractTextContent(msg); got != "full reply" {
		t.Fatalf("got %q, want %q", got, "full reply")
	}
}

func TestExtractTextContentReadsBotInvokeMessage(t *testing.T) {
	msg := &waE2E.Message{
		BotInvokeMessage: &waE2E.FutureProofMessage{
			Message: &waE2E.Message{Conversation: protoString("bot reply")},
		},
	}

	if got := extractTextContent(msg); got != "bot reply" {
		t.Fatalf("got %q, want %q", got, "bot reply")
	}
}

func TestExtractTextContentKeepsSystemMessageFallback(t *testing.T) {
	msg := &waE2E.Message{ProtocolMessage: &waE2E.ProtocolMessage{}}

	if got := extractTextContent(msg); got != "🔧 System Message" {
		t.Fatalf("got %q, want %q", got, "🔧 System Message")
	}
}
