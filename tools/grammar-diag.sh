#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-2.0-only
# Copyright (C) 2026 Sergei Timoshchenko

set -euo pipefail

if [ "$#" -lt 2 ]; then
    echo "Usage: $0 <grammar.g4> <file1.dml> [file2.dml ...]" >&2
    exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

GRAMMAR_PATH="$1"
shift

if [ ! -f "$GRAMMAR_PATH" ]; then
    echo "Error: grammar file not found: $GRAMMAR_PATH" >&2
    exit 1
fi

for f in "$@"; do
    if [ ! -f "$f" ]; then
        echo "Error: DML file not found: $f" >&2
        exit 1
    fi
done

ANTLR_JAR="${ANTLR_JAR:-$REPO_ROOT/build/deps/antlr-4.13.2-complete.jar}"
if [ ! -f "$ANTLR_JAR" ]; then
    echo "Error: ANTLR jar not found at $ANTLR_JAR" >&2
    echo "Run 'make build/deps/antlr-4.13.2-complete.jar' or set ANTLR_JAR." >&2
    exit 1
fi

TOP_N="${TOP_N:-25}"

GRAMMAR_NAME="$(awk '/^[[:space:]]*grammar[[:space:]]+[A-Za-z_][A-Za-z0-9_]*[[:space:]]*;/ { gsub(/;/, "", $2); print $2; exit }' "$GRAMMAR_PATH")"
if [ -z "$GRAMMAR_NAME" ]; then
    echo "Error: could not determine grammar name from $GRAMMAR_PATH" >&2
    exit 1
fi

START_RULE="${START_RULE:-$(awk '/^[a-z][a-zA-Z0-9_]*[[:space:]]*$/ { rule=$1; next } /^[[:space:]]*:/ { if (rule != "") { print rule; exit } } { rule="" }' "$GRAMMAR_PATH")}"
if [ -z "$START_RULE" ]; then
    START_RULE="$GRAMMAR_NAME"
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

# Strip Go-specific inline action blocks so Java ANTLR can compile the grammar.
sed 's/{p\.checkDmlVersion(localctx)}//' "$GRAMMAR_PATH" > "$TMP_DIR/$GRAMMAR_NAME.g4"

java -Xmx500M -cp "$ANTLR_JAR" org.antlr.v4.Tool -o "$TMP_DIR" "$TMP_DIR/$GRAMMAR_NAME.g4"
cp "$SCRIPT_DIR/GrammarDiag.java" "$TMP_DIR/GrammarDiag.java"
javac -cp "$TMP_DIR:$ANTLR_JAR" -d "$TMP_DIR" "$TMP_DIR"/*.java
java -cp "$TMP_DIR:$ANTLR_JAR" GrammarDiag "$GRAMMAR_NAME" "$START_RULE" "$TOP_N" "$@"
