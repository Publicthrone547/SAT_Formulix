#!/bin/sh
# Fails when a commit names an AI assistant as author or co-author
# (trailers, author or committer fields). Checks the whole history.
set -eu
pattern='co-authored-by:|generated with|claude|anthropic|openai|chatgpt|copilot|gemini|codex|🤖'
bad=$(git log --format='%H %an <%ae> %cn <%ce>%n%B' | grep -inE "$pattern" || true)
if [ -n "$bad" ]; then
	echo "$bad"
	echo "these commits carry attribution lines; rewrite them before pushing"
	exit 1
fi
echo "no attribution lines in the history"
