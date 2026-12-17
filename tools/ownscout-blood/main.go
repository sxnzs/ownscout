// Command ownscout-blood collects verified literal hits and ranked Go context.
package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"

	"ownscout/internal/contract"
	"ownscout/internal/evidence"
	"ownscout/internal/node"
	"ownscout/internal/nodepacket"
)

var errNoMatch = errors.New("no matching lines; check the query and file extension")

type options struct {
	repo, query, ext string
	limit            int
}

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "context" || os.Args[1] == "expand") {
		os.Exit(contextCommand(os.Args[1], os.Args[2:], os.Stdout, os.Stderr))
	}
	var opts options
	flag.StringVar(&opts.repo, "repo", "", "Git working-tree root (required)")
	flag.StringVar(&opts.query, "query", "", "single-line literal to search for (required)")
	flag.StringVar(&opts.ext, "ext", "", "restrict discovery to this extension, e.g. go")
	flag.IntVar(&opts.limit, "limit", 64, "maximum matching lines (1-512); fail rather than truncate")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: ownscout-blood --repo DIR --query TEXT [--ext EXT] [--limit N] > packet.json")
		fmt.Fprintln(os.Stderr, "       ownscout-blood context --repo DIR --query QUESTION [--json]")
		fmt.Fprintln(os.Stderr, "       ownscout-blood expand --repo DIR --ref REF [--json]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 0 || opts.repo == "" || opts.query == "" || !utf8.ValidString(opts.query) ||
		strings.ContainsAny(opts.query, "\r\n") || opts.limit < 1 || opts.limit > 512 {
		flag.Usage()
		os.Exit(2)
	}
	data, err := collect(opts)
	if err == nil {
		_, err = os.Stdout.Write(data)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ownscout-blood:", err)
		if errors.Is(err, errNoMatch) {
			os.Exit(1)
		}
		os.Exit(2)
	}
}

func head(repo string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-prefix", "--verify", "HEAD")
	cmd.Dir = repo
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("need a Git working tree with a commit: %w", err)
	}
	prefix, commit, ok := strings.Cut(string(out), "\n")
	if !ok || prefix != "" {
		return "", errors.New("--repo must be the Git working-tree root")
	}
	return strings.TrimSpace(commit), nil
}

func collect(opts options) ([]byte, error) {
	root, err := evidence.ResolveRoot(opts.repo)
	if err != nil {
		return nil, err
	}
	commit, err := head(root)
	if err != nil {
		return nil, err
	}
	packet := newPacket(commit, "bfd+bgrep", opts.limit)
	if err := search(root, opts, &packet); err != nil {
		return nil, err
	}
	return verify(root, &packet)
}

func newPacket(commit, tool string, limit int) contract.Packet {
	return contract.Packet{
		SchemaVersion: contract.SchemaVersionV1,
		PacketID:      "blood-" + rand.Text(),
		RequestID:     "search-" + rand.Text(),
		RepoRoot:      ".",
		HeadCommit:    commit,
		IssuedAt:      time.Now().UTC().Format(time.RFC3339),
		Outcome:       contract.OutcomeComplete,
		Freshness:     contract.Freshness{HeadCommit: commit, Status: "current"},
		Authorization: contract.Authorization{Level: "manual"},
		Budget:        contract.Budget{MaxEvidence: limit, MaxBytes: 1 << 20},
		Degradations:  []string{},
		Provenance:    contract.Provenance{Collector: "ownscout-blood", Tool: tool},
	}
}

func verify(root string, packet *contract.Packet) ([]byte, error) {
	if len(packet.Evidence) == 0 {
		return nil, errNoMatch
	}
	report, err := evidence.VerifyPacket(root, *packet)
	if err != nil {
		return nil, err
	}
	for i, result := range report.Results {
		if result.Status != "verified" {
			return nil, fmt.Errorf("recheck %q:%d: %s", result.Path, result.LineStart, result.Message)
		}
		packet.Evidence[i].VerifierStatus = result.Status
	}
	current, err := head(root)
	if err != nil {
		return nil, err
	}
	if current != packet.HeadCommit {
		return nil, errors.New("HEAD changed during collection; run again")
	}
	packet.PacketHash, err = node.CanonicalPacketBinding(*packet)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(packet)
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')
	if _, violations := nodepacket.DecodeValid(data); len(violations) != 0 {
		return nil, fmt.Errorf("generated packet rejected: %s: %s", violations[0].Field, violations[0].Message)
	}
	return data, nil
}
