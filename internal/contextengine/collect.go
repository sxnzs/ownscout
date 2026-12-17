package contextengine

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"time"

	"ownscout/internal/contract"
	"ownscout/internal/evidence"
	"ownscout/internal/node"
	"ownscout/internal/nodepacket"
)

// ErrNoMatch means a literal collection found no matching lines.
var ErrNoMatch = errors.New("no matching lines; check the query and file extension")

// CollectOptions configures a literal search packet collection.
type CollectOptions struct {
	Repo, Query, Ext string
	Limit            int
}

// Collect searches a Git working-tree root for a single-line literal, hashes
// each observed line, rechecks it, confirms HEAD stayed stable, and returns one
// verified packet-v1 document.
func Collect(opts CollectOptions) ([]byte, error) {
	root, err := evidence.ResolveRoot(opts.Repo)
	if err != nil {
		return nil, err
	}
	commit, err := head(root)
	if err != nil {
		return nil, err
	}
	packet := newPacket(commit, "bfd+bgrep", opts.Limit)
	if err := search(root, opts, &packet); err != nil {
		return nil, err
	}
	return verify(root, &packet)
}

func head(repo string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-prefix", "--verify", "HEAD")
	cmd.Dir = repo
	out, err := cmd.Output()
	if err != nil {
		return "", errors.New("need a Git working tree with a commit")
	}
	prefix, commit, ok := strings.Cut(string(out), "\n")
	if !ok || prefix != "" {
		return "", errors.New("--repo must be the Git working-tree root")
	}
	return strings.TrimSpace(commit), nil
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
		Provenance:    contract.Provenance{Collector: "ownscout", Tool: tool},
	}
}

func verify(root string, packet *contract.Packet) ([]byte, error) {
	if len(packet.Evidence) == 0 {
		return nil, ErrNoMatch
	}
	report, err := evidence.VerifyPacket(root, *packet)
	if err != nil {
		return nil, err
	}
	for i, result := range report.Results {
		if result.Status != "verified" {
			return nil, errors.New("collected evidence failed verification")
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
		return nil, errors.New("generated packet rejected: " + violations[0].Field + ": " + violations[0].Message)
	}
	return data, nil
}
