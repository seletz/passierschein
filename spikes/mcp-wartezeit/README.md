# MCP client wait time spike

Throwaway code for issue #232. It is not production code. Do not use it in the product.

`wait-server` is an MCP server on stdio with one tool `wait`.
The tool answers after `delay_seconds`.
With `progress` set, it sends a progress notification every `progress_every` seconds.
It writes a log line with the time for each step to the file in `WAIT_LOG`:
call start, each progress notification, the end of the context (client cancel or close) and the answer.

```sh
go build -o "$TMPDIR/wait-server" ./cmd/wait-server
WAIT_LOG=/tmp/wait.log "$TMPDIR/wait-server"
```

The report is in `docs/explanation/spikes/91-wartezeit-mcp-client.md`.
