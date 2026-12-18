#!/bin/sh
# usage: run.sh name delay progress [server_timeout_ms]
D=$SCRATCH
N=$1; DELAY=$2; PROG=$3; TMO=$4
if [ -n "$TMO" ]; then EXTRA=",\"timeout\":$TMO"; else EXTRA=""; fi
cat > $D/spike/$N.json <<EOT
{"mcpServers":{"wait":{"command":"$D/wait-server","env":{"WAIT_LOG":"$D/spike/$N.log"}$EXTRA}}}
EOT
cd $D/spike
S=$(date +%s)
echo "start $(date -u +%H:%M:%S)" > $N.out
claude -p --model haiku --mcp-config $N.json --strict-mcp-config --allowedTools "mcp__wait__wait" --no-session-persistence --output-format json --max-turns 4 "Call the tool mcp__wait__wait exactly once with delay_seconds=$DELAY progress=$PROG progress_every=30. Never call it a second time, even if it fails. Then reply with the exact text or error text the tool returned and nothing else." < /dev/null >> $N.out 2>&1
echo "end $(date -u +%H:%M:%S) elapsed $(( $(date +%s) - S ))s" >> $N.out
