package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"ownscout/internal/contract"
	"ownscout/internal/evidence"
)

type contextOptions struct {
	repo, query, ref           string
	limit, budget              int
	tests, cache, json, packet bool
}

type excerpt struct {
	Path    string   `json:"path"`
	Symbol  string   `json:"symbol"`
	First   int      `json:"line_start"`
	Last    int      `json:"line_end"`
	Matched []string `json:"matched,omitempty"`
	Via     string   `json:"via,omitempty"`
	Text    string   `json:"text"`
	Ref     string   `json:"ref"`
}

type response struct {
	Head    string           `json:"head"`
	Index   inventory        `json:"index"`
	Results []excerpt        `json:"results"`
	Omitted int              `json:"omitted"`
	Packet  *contract.Packet `json:"packet,omitempty"`
}

var (
	errNoContext = errors.New("no matching Go declarations; try another term or --tests")
	errStale     = errors.New("reference changed or unavailable; rerun context")
	errBudget    = errors.New("response does not fit; increase --budget-bytes")
)

func contextCommand(mode string, args []string, out, diagnostics io.Writer) int {
	var opts contextOptions
	flags := flag.NewFlagSet("ownscout-blood "+mode, flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	flags.StringVar(&opts.repo, "repo", "", "Git working-tree root (required)")
	flags.BoolVar(&opts.json, "json", false, "emit one JSON object")
	flags.BoolVar(&opts.packet, "with-packet", false, "include reusable packet-v1 evidence (requires --json)")
	if mode == "context" {
		flags.StringVar(&opts.query, "query", "", "question or symbol (required)")
		flags.IntVar(&opts.limit, "limit", 6, "maximum declarations (1-32)")
		flags.BoolVar(&opts.tests, "tests", false, "include Go test files")
		flags.BoolVar(&opts.cache, "cache", false, "reuse parsed Go metadata in the user cache")
	} else {
		flags.StringVar(&opts.ref, "ref", "", "full reference from context (required)")
		opts.tests, opts.limit = true, 1
	}
	budget := 4096
	if mode == "expand" {
		budget = 65536
	}
	flags.IntVar(&opts.budget, "budget-bytes", budget, "maximum serialized output bytes (1-1048576)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || opts.repo == "" || opts.packet && !opts.json ||
		opts.limit < 1 || opts.limit > 32 || opts.budget < 1 || opts.budget > 1<<20 ||
		mode == "context" && (strings.TrimSpace(opts.query) == "" || !utf8.ValidString(opts.query) || len(opts.query) > 4096) ||
		mode == "expand" && strings.LastIndexByte(opts.ref, '#') <= 0 {
		flags.Usage()
		return 2
	}
	data, err := runContext(opts)
	if err == nil {
		_, err = out.Write(data)
	}
	if err != nil {
		fmt.Fprintln(diagnostics, "ownscout-blood:", err)
		if errors.Is(err, errNoContext) || errors.Is(err, errStale) {
			return 1
		}
		return 2
	}
	return 0
}

func (r response) render(machine bool) ([]byte, error) {
	if machine {
		data, err := json.Marshal(r)
		return append(data, '\n'), err
	}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%d verified Go excerpts · %d omitted · %d files (%d cached) · HEAD %.12s\n",
		len(r.Results), r.Omitted, r.Index.Files, r.Index.Reused, r.Head)
	for _, file := range r.Index.Skipped {
		fmt.Fprintf(&buf, "Skipped %q (Go parse error)\n", file)
	}
	for i, e := range r.Results {
		reasons := append([]string{}, e.Matched...)
		if e.Via != "" {
			reasons = append(reasons, e.Via)
		}
		fmt.Fprintf(&buf, "\n%d. %s  %s:%d-%d  [%s]\n%sRef: %s\n",
			i+1, e.Symbol, e.Path, e.First, e.Last, strings.Join(reasons, ", "), e.Text, e.Ref)
	}
	return buf.Bytes(), nil
}

func runContext(opts contextOptions) ([]byte, error) {
	repo, err := evidence.ResolveRoot(opts.repo)
	if err != nil {
		return nil, err
	}
	commit, err := head(repo)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(repo)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	var only string
	if opts.ref != "" {
		only = opts.ref[:strings.LastIndexByte(opts.ref, '#')]
	}
	docs, stats, err := buildIndex(root, opts.cache, opts.tests, only)
	if err != nil {
		return nil, err
	}
	if only == "" {
		hits, err := fileHits(repo, opts.query, docs)
		if err != nil {
			return nil, err
		}
		docs = rank(docs, opts.query, hits)
		if len(docs) == 0 {
			if len(stats.Skipped) != 0 {
				return nil, fmt.Errorf("no matches in parsed files; %d files failed to parse", len(stats.Skipped))
			}
			return nil, errNoContext
		}
	} else {
		var found *document
		for _, d := range docs {
			if d.ref() == opts.ref {
				found = d
				break
			}
		}
		if found == nil {
			return nil, errStale
		}
		docs = []*document{found}
	}
	return pack(root, commit, stats, docs, opts)
}

// Bind expansion to the entire file, including code just outside the preview.
func (d *document) ref() string {
	return fmt.Sprintf("%s#%d-%d:%s", d.file, d.First, d.Last, d.hash)
}

func (d *document) lines(root *os.Root) ([]string, error) {
	src, err := readSource(root, d.file)
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(src)) != d.hash {
		return nil, errStale
	}
	lines := strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n")
	if d.First < 1 || d.Last < d.First || d.Last > len(lines) {
		return nil, fmt.Errorf("invalid index entry for %q; retry without --cache", d.file)
	}
	return lines[d.First-1 : d.Last], nil
}

func (d *document) focus(lines []string) int {
	best, at := 0, 0
	for i, line := range lines {
		terms := frequencies(line)
		score := 0
		for _, term := range d.matches {
			if terms[term] > 0 {
				score++
			}
		}
		if score > best {
			best, at = score, i
		}
	}
	return at
}

func (d *document) excerpt(lines []string, focus, width int) excerpt {
	start := min(max(0, focus-width/3), len(lines)-width)
	return excerpt{
		Path: d.file, Symbol: d.Name, Ref: d.ref(), Matched: d.matches, Via: d.via,
		First: d.First + start, Last: d.First + start + width - 1,
		Text: strings.Join(lines[start:start+width], "\n") + "\n",
	}
}

func pack(root *os.Root, commit string, stats inventory, docs []*document, opts contextOptions) ([]byte, error) {
	r := response{Head: commit, Index: stats, Omitted: len(docs)}
	p := newPacket(commit, "bfd+go/ast", opts.limit)
	if opts.ref == "" {
		p.Provenance.Tool = "bfd+bgrep+go/ast"
	}
	if opts.packet {
		// Reserve the exact digest width while measuring the final JSON.
		p.PacketHash = strings.Repeat("0", 64)
		r.Packet = &p
	}
next:
	for _, d := range docs {
		lines, err := d.lines(root)
		if err != nil {
			return nil, err
		}
		width, focus := len(lines), 0
		if opts.ref == "" {
			width = min(width, 12)
			focus = d.focus(lines)
		}
		for ; width > 0; width /= 2 {
			e := d.excerpt(lines, focus, width)
			trial, packet := r, p
			trial.Results = append(r.Results, e)
			trial.Omitted--
			packet.Budget.UsedEvidence++
			packet.Budget.UsedBytes += int64(len(e.Text))
			packet.Evidence = append(p.Evidence, contract.Evidence{
				EvidenceID: fmt.Sprintf("span-%d", len(trial.Results)), Kind: "source", Path: e.Path,
				LineStart: e.First, LineEnd: e.Last, Commit: commit, CollectedAt: p.IssuedAt,
				Source: "go/ast", ContentHash: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(e.Text))),
				VerifierStatus: "verified",
			})
			if opts.packet {
				trial.Packet = &packet
			}
			data, err := trial.render(opts.json)
			if err != nil {
				return nil, err
			}
			if len(data) <= opts.budget {
				r, p = trial, packet
				if len(r.Results) == opts.limit {
					break next
				}
				continue next
			}
			if opts.ref != "" {
				break
			}
		}
		break // Only emit a prefix of the ranked list.
	}
	if len(r.Results) == 0 {
		return nil, errBudget
	}
	if _, err := verify(root.Name(), &p); err != nil {
		return nil, err
	}
	if opts.packet {
		r.Packet = &p
	}
	return r.render(opts.json)
}
