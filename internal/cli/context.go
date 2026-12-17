package cli

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"ownscout/internal/contextengine"
)

func contextFailure(out io.Writer, jsonOutput bool, command, summary, detail, next string, code int) int {
	return result(out, jsonOutput, resultData{
		Command:    command,
		OK:         false,
		Summary:    summary,
		Details:    []string{detail},
		NextAction: next,
	}, code)
}

func boundedInt(raw string, fallback, low, high int, name string) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < low || n > high {
		return 0, fmt.Errorf("%s must be an integer between %d and %d", name, low, high)
	}
	return n, nil
}

func contextQuery(flags map[string]string, jsonOutput bool, out io.Writer) int {
	limit, err := boundedInt(flags["--limit"], 6, 1, 32, "--limit")
	if err != nil {
		return contextFailure(out, jsonOutput, "context", "context options are invalid", err.Error(), "Run 'ownscout context --help'.", 2)
	}
	budget, err := boundedInt(flags["--budget-bytes"], 4096, 1, 1<<20, "--budget-bytes")
	if err != nil {
		return contextFailure(out, jsonOutput, "context", "context options are invalid", err.Error(), "Run 'ownscout context --help'.", 2)
	}
	query := flags["--query"]
	if strings.TrimSpace(query) == "" || !utf8.ValidString(query) || len(query) > 4096 {
		return contextFailure(out, jsonOutput, "context", "context query is invalid", "query must be non-empty UTF-8 of at most 4096 bytes", "Provide a shorter question or symbol with --query.", 2)
	}
	opts := contextengine.QueryOptions{
		Repo: flags["--repo"], Query: query, Limit: limit, Budget: budget,
		Tests: flags["--tests"] != "", Cache: flags["--cache"] != "",
		JSON: jsonOutput, Packet: flags["--with-packet"] != "",
	}
	if opts.Packet && !jsonOutput {
		return contextFailure(out, jsonOutput, "context", "context options are invalid", "--with-packet requires --json", "Add --json to export the packet with the context response.", 2)
	}
	data, err := contextengine.Run(opts)
	if err != nil {
		if errors.Is(err, contextengine.ErrNoContext) || errors.Is(err, contextengine.ErrStale) {
			return contextFailure(out, jsonOutput, "context", "no verified context found", err.Error(), "Try another term, pass --tests, or rerun context.", 1)
		}
		if errors.Is(err, contextengine.ErrBudget) {
			return contextFailure(out, jsonOutput, "context", "context response does not fit the budget", err.Error(), "Increase --budget-bytes or reduce --limit.", 2)
		}
		return contextFailure(out, jsonOutput, "context", "context query failed", err.Error(), "Check --repo and that Git, bfd and bgrep are available.", 2)
	}
	if _, err := out.Write(data); err != nil {
		return 2
	}
	return 0
}

func contextExpand(flags map[string]string, jsonOutput bool, out io.Writer) int {
	budget, err := boundedInt(flags["--budget-bytes"], 65536, 1, 1<<20, "--budget-bytes")
	if err != nil {
		return contextFailure(out, jsonOutput, "context expand", "context options are invalid", err.Error(), "Run 'ownscout context expand --help'.", 2)
	}
	ref := flags["--ref"]
	if strings.LastIndexByte(ref, '#') <= 0 {
		return contextFailure(out, jsonOutput, "context expand", "context reference is invalid", "ref must be a full reference from context", "Copy the Ref value from a context result.", 2)
	}
	opts := contextengine.QueryOptions{
		Repo: flags["--repo"], Ref: ref, Limit: 1, Budget: budget, Tests: true,
		JSON: jsonOutput, Packet: flags["--with-packet"] != "",
	}
	if opts.Packet && !jsonOutput {
		return contextFailure(out, jsonOutput, "context expand", "context options are invalid", "--with-packet requires --json", "Add --json to export the packet with the expanded declaration.", 2)
	}
	data, err := contextengine.Run(opts)
	if err != nil {
		if errors.Is(err, contextengine.ErrStale) {
			return contextFailure(out, jsonOutput, "context expand", "reference changed or unavailable", err.Error(), "Rerun context for a fresh reference.", 1)
		}
		if errors.Is(err, contextengine.ErrBudget) {
			return contextFailure(out, jsonOutput, "context expand", "expanded declaration does not fit the budget", err.Error(), "Increase --budget-bytes.", 2)
		}
		return contextFailure(out, jsonOutput, "context expand", "context expansion failed", err.Error(), "Check --repo and that Git, bfd and bgrep are available.", 2)
	}
	if _, err := out.Write(data); err != nil {
		return 2
	}
	return 0
}

func collectPacket(flags map[string]string, jsonOutput bool, out io.Writer) int {
	limit, err := boundedInt(flags["--limit"], 64, 1, 512, "--limit")
	if err != nil {
		return contextFailure(out, jsonOutput, "collect", "collect options are invalid", err.Error(), "Run 'ownscout collect --help'.", 2)
	}
	query := flags["--query"]
	if !utf8.ValidString(query) || strings.ContainsAny(query, "\r\n") {
		return contextFailure(out, jsonOutput, "collect", "collect query is invalid", "query must be valid UTF-8 without newlines", "Provide one single-line literal with --query.", 2)
	}
	data, err := contextengine.Collect(contextengine.CollectOptions{
		Repo: flags["--repo"], Query: query, Ext: flags["--ext"], Limit: limit,
	})
	if err != nil {
		if errors.Is(err, contextengine.ErrNoMatch) {
			return contextFailure(out, jsonOutput, "collect", "no matching lines", err.Error(), "Check the literal query and --ext.", 1)
		}
		return contextFailure(out, jsonOutput, "collect", "collection failed", err.Error(), "Check --repo, the match budget, and that Git, bfd and bgrep are available.", 2)
	}
	if _, err := out.Write(data); err != nil {
		return 2
	}
	return 0
}
