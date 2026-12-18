package client

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/seletz/passierschein/internal/protocol"
)

// T54, D84: the daemon rejects a node before it reads a message and then
// ends the connection. The client names the reason also if the connection
// ended before the client sent its first message.
func TestHelloAfterRejection(t *testing.T) {
	ours, theirs := net.Pipe()
	c := NewAgent(ours)
	t.Cleanup(func() { _ = c.Close() })
	line, err := protocol.Encode(&protocol.ErrorResponse{Error: *protocol.Errorf(protocol.CodePeerRejected, "rejected")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := theirs.Write(append(line, '\n')); err != nil {
		t.Fatal(err)
	}
	_ = theirs.Close()
	<-c.Done()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := c.Hello(ctx, "beispiel", "coding-agent"); protocol.CodeOf(err) != protocol.CodePeerRejected {
		t.Errorf("error = %v, want peer_rejected", err)
	}
}
