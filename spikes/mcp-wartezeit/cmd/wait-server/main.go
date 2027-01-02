// Command wait-server is a throwaway MCP server for the spike of issue
// 232. Its tool "wait" answers after a set delay, with or without
// progress notifications, and logs what it sees.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var (
	logMu sync.Mutex
	logF  = os.Stderr
)

func logf(format string, a ...any) {
	logMu.Lock()
	defer logMu.Unlock()
	fmt.Fprintf(logF, "%s %s\n", time.Now().UTC().Format("15:04:05.000"), fmt.Sprintf(format, a...))
}

type waitArgs struct {
	DelaySeconds  int  `json:"delay_seconds" jsonschema:"seconds until the answer"`
	Progress      bool `json:"progress,omitempty" jsonschema:"send progress notifications"`
	ProgressEvery int  `json:"progress_every,omitempty" jsonschema:"seconds between progress notifications, default 30"`
}

func wait(ctx context.Context, req *mcp.CallToolRequest, a waitArgs) (*mcp.CallToolResult, any, error) {
	tok := req.Params.GetProgressToken()
	logf("call start delay=%ds progress=%v token=%v", a.DelaySeconds, a.Progress, tok)
	every := a.ProgressEvery
	if every <= 0 {
		every = 30
	}
	start := time.Now()
	end := time.NewTimer(time.Duration(a.DelaySeconds) * time.Second)
	defer end.Stop()
	tick := time.NewTicker(time.Duration(every) * time.Second)
	defer tick.Stop()
	n := 0
	for {
		select {
		case <-ctx.Done():
			logf("context ended after %s: %v", time.Since(start).Round(time.Second), context.Cause(ctx))
			return nil, nil, ctx.Err()
		case <-tick.C:
			if !a.Progress || tok == nil {
				continue
			}
			n++
			err := req.Session.NotifyProgress(ctx, &mcp.ProgressNotificationParams{
				ProgressToken: tok, Progress: float64(n), Message: "waiting",
			})
			logf("progress %d sent after %s err=%v", n, time.Since(start).Round(time.Second), err)
		case <-end.C:
			logf("answer after %s", time.Since(start).Round(time.Second))
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "answered after delay"}}}, nil, nil
		}
	}
}

func main() {
	if p := os.Getenv("WAIT_LOG"); p != "" {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			log.Fatal(err)
		}
		logF = f
	}
	logf("server start pid=%d", os.Getpid())
	s := mcp.NewServer(&mcp.Implementation{Name: "wait", Version: "0"}, nil)
	mcp.AddTool(s, &mcp.Tool{Name: "wait", Description: "Answers after delay_seconds. Optional progress notifications."}, wait)
	err := s.Run(context.Background(), &mcp.StdioTransport{})
	logf("server end: %v", err)
}
