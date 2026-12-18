package contextengine

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"ownscout/internal/contract"
	"ownscout/internal/evidence"
)

// QueryOptions configures a verified context query or expansion.
type QueryOptions struct {
	Repo, Query, Ref           string
	Limit, Budget              int
	Tests, Cache, JSON, Packet bool
}

type excerpt struct {
	ID          string   `json:"id"`
	Path        string   `json:"path"`
	Symbol      string   `json:"symbol"`
	First       int      `json:"line_start"`
	Last        int      `json:"line_end"`
	Matched     []string `json:"matched,omitempty"`
	Via         string   `json:"via,omitempty"`
	Text        string   `json:"text"`
	ContentHash string   `json:"content_hash"`
	Freshness   string   `json:"freshness"`
	Ref         string   `json:"ref"`
}

type relation struct {
	From   string `json:"from"`
	FromID string `json:"from_id,omitempty"`
	To     string `json:"to"`
	ToID   string `json:"to_id,omitempty"`
	Kind   string `json:"kind"`
	Basis  string `json:"basis"`
}

type response struct {
	ContextID   string           `json:"context_id"`
	Head        string           `json:"head"`
	Lead        string           `json:"lead"`
	Index       inventory        `json:"index"`
	Results     []excerpt        `json:"results"`
	Relations   []relation       `json:"relations"`
	Uncertainty []string         `json:"uncertainty"`
	Omitted     int              `json:"omitted"`
	Next        []string         `json:"next"`
	Packet      *contract.Packet `json:"packet,omitempty"`
}

var (
	// ErrNoContext means the query matched no Go declarations.
	ErrNoContext = errors.New("no matching Go declarations; try another term or --tests")
	// ErrStale means a reference no longer matches the file on disk.
	ErrStale = errors.New("reference changed or unavailable; rerun context")
	// ErrBudget means the response cannot fit in the requested budget.
	ErrBudget = errors.New("response does not fit; increase --budget-bytes")
)

func (r response) render(machine bool) ([]byte, error) {
	if machine {
		data, err := json.Marshal(r)
		return append(data, '\n'), err
	}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%s | %s\n", r.ContextID, r.Lead)
	fmt.Fprintf(&buf, "%d verified Go excerpts · %d omitted · %d files (%d cached) · HEAD %.12s\n",
		len(r.Results), r.Omitted, r.Index.Files, r.Index.Reused, r.Head)
	for _, file := range r.Index.Skipped {
		fmt.Fprintf(&buf, "Skipped %q (Go parse error)\n", file)
	}
	for _, e := range r.Results {
		reasons := append([]string{}, e.Matched...)
		if e.Via != "" {
			reasons = append(reasons, e.Via)
		}
		fmt.Fprintf(&buf, "\n%s. %s  %s:%d-%d  [%s]  %s (%s)\n%sRef: %s\n",
			e.ID, e.Symbol, e.Path, e.First, e.Last, strings.Join(reasons, ", "), e.ContentHash, e.Freshness, e.Text, e.Ref)
	}
	if len(r.Relations) != 0 {
		buf.WriteString("\nRelations:\n")
		for _, rel := range r.Relations {
			fmt.Fprintf(&buf, "  %s -> %s: %s (%s)\n", rel.From, rel.To, rel.Kind, rel.Basis)
		}
	}
	if len(r.Uncertainty) != 0 {
		buf.WriteString("\nUncertainty:\n")
		for _, item := range r.Uncertainty {
			fmt.Fprintf(&buf, "  - %s\n", item)
		}
	}
	if len(r.Next) != 0 {
		buf.WriteString("\nNext:\n")
		for _, item := range r.Next {
			fmt.Fprintf(&buf, "  - %s\n", item)
		}
	}
	return buf.Bytes(), nil
}

// Run ranks Go declarations for a query or expands one reference, returning
// only verified excerpts within the configured budget.
func Run(opts QueryOptions) ([]byte, error) {
	if opts.Ref != "" && strings.LastIndexByte(opts.Ref, '#') <= 0 {
		return nil, ErrStale
	}
	repo, err := evidence.ResolveRoot(opts.Repo)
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
	if opts.Ref != "" {
		only = opts.Ref[:strings.LastIndexByte(opts.Ref, '#')]
	}
	docs, stats, err := buildIndex(root, opts.Cache, opts.Tests, only)
	if err != nil {
		return nil, err
	}
	if only == "" {
		hits, err := fileHits(repo, opts.Query, docs)
		if err != nil {
			return nil, err
		}
		docs = rank(docs, opts.Query, hits)
		if len(docs) == 0 {
			if len(stats.Skipped) != 0 {
				return nil, fmt.Errorf("no matches in parsed files; %d files failed to parse", len(stats.Skipped))
			}
			return nil, ErrNoContext
		}
	} else {
		var found *document
		for _, d := range docs {
			if d.ref() == opts.Ref {
				found = d
				break
			}
		}
		if found == nil {
			return nil, ErrStale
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
		return nil, ErrStale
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
	text := strings.Join(lines[start:start+width], "\n") + "\n"
	return excerpt{
		Path: d.file, Symbol: d.Name, Ref: d.ref(), Matched: d.matches, Via: d.via,
		First: d.First + start, Last: d.First + start + width - 1,
		Text: text, ContentHash: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(text))), Freshness: "current",
	}
}

func contextID(commit string, opts QueryOptions) string {
	key := "context-v1\n" + commit + "\n" + opts.Query
	if opts.Ref != "" {
		key = "expand-v1\n" + commit + "\n" + opts.Ref
	}
	sum := sha256.Sum256([]byte(key))
	return fmt.Sprintf("ctx-%x", sum[:6])
}

func leadFor(results []excerpt, expanded bool) string {
	if len(results) == 0 {
		return "No verified Go excerpts matched."
	}
	top := results[0]
	if expanded {
		return fmt.Sprintf("Expanded verified declaration %s in %s:%d-%d.", top.Symbol, top.Path, top.First, top.Last)
	}
	if len(results) == 1 {
		return fmt.Sprintf("Top verified match is %s in %s:%d-%d.", top.Symbol, top.Path, top.First, top.Last)
	}
	return fmt.Sprintf("Top verified match is %s in %s:%d-%d; %d more verified excerpt(s) follow.",
		top.Symbol, top.Path, top.First, top.Last, len(results)-1)
}

func relationsFor(results []excerpt, docs []*document) []relation {
	relations := []relation{}
	byName := map[string]int{}
	ambiguous := map[string]bool{}
	for i, d := range docs {
		if _, seen := byName[d.Name]; seen {
			ambiguous[d.Name] = true
		}
		byName[d.Name] = i
	}
	used := map[string]bool{}
	add := func(rel relation) {
		key := rel.From + "\x00" + rel.To + "\x00" + rel.Kind
		if used[key] {
			return
		}
		used[key] = true
		relations = append(relations, rel)
	}
	for i, d := range docs {
		switch {
		case strings.HasPrefix(d.via, "called by "):
			caller := strings.TrimPrefix(d.via, "called by ")
			rel := relation{From: caller, To: results[i].Symbol, ToID: results[i].ID, Kind: "calls", Basis: "syntax hint, not type-checked"}
			if at, ok := byName[caller]; ok && !ambiguous[caller] {
				rel.FromID = results[at].ID
			}
			add(rel)
		case strings.HasPrefix(d.via, "calls "):
			callee := strings.TrimPrefix(d.via, "calls ")
			rel := relation{From: results[i].Symbol, FromID: results[i].ID, To: callee, Kind: "calls", Basis: "syntax hint, not type-checked"}
			if at, ok := byName[callee]; ok && !ambiguous[callee] {
				rel.ToID = results[at].ID
			}
			add(rel)
		}
	}
	return relations
}

func uncertaintyFor(results []excerpt, stats inventory, opts QueryOptions, omitted int, truncated bool) []string {
	items := []string{}
	if opts.Ref != "" {
		items = append(items, "Expansion is bound to the whole file digest; it proves the file is unchanged, not that the code is correct.")
	} else {
		items = append(items, "Ranking is lexical BM25 with syntax-only call hints; relevance is not semantic proof and a paraphrase with no shared terms can be missed.")
		if truncated {
			items = append(items, "Excerpts are previews; expand a reference for the full declaration.")
		}
	}
	if len(stats.Skipped) != 0 {
		items = append(items, fmt.Sprintf("%d Go file(s) failed to parse and were skipped.", len(stats.Skipped)))
	}
	if omitted > 0 {
		items = append(items, fmt.Sprintf("%d ranked declaration(s) are omitted from this response.", omitted))
	}
	return items
}

func nextActions(results []excerpt, opts QueryOptions, omitted int) []string {
	items := []string{}
	if opts.Ref == "" && len(results) != 0 {
		items = append(items, fmt.Sprintf("Expand %s for the full declaration: ownscout context expand --repo <dir> --ref '%s'", results[0].ID, results[0].Ref))
	}
	if !opts.Packet {
		items = append(items, "Rerun with --json --with-packet to export verifiable evidence for these excerpts.")
	} else {
		items = append(items, "Verify the exported packet with ownscout evidence verify --relocate.")
	}
	if omitted > 0 {
		items = append(items, "Increase --limit or --budget-bytes to include omitted declarations, or narrow the query.")
	}
	return items
}

func summarize(r *response, docs []*document, stats inventory, opts QueryOptions, truncated bool) {
	r.Lead = leadFor(r.Results, opts.Ref != "")
	r.Relations = relationsFor(r.Results, docs)
	r.Uncertainty = uncertaintyFor(r.Results, stats, opts, r.Omitted, truncated)
	r.Next = nextActions(r.Results, opts, r.Omitted)
}

func pack(root *os.Root, commit string, stats inventory, docs []*document, opts QueryOptions) ([]byte, error) {
	r := response{ContextID: contextID(commit, opts), Head: commit, Index: stats, Omitted: len(docs), Relations: []relation{}, Uncertainty: []string{}, Next: []string{}}
	p := newPacket(commit, "bfd+go/ast", opts.Limit)
	if opts.Ref == "" {
		p.Provenance.Tool = "bfd+bgrep+go/ast"
	}
	if opts.Packet {
		// Reserve the exact digest width while measuring the final JSON.
		p.PacketHash = strings.Repeat("0", 64)
		r.Packet = &p
	}
	selected := []*document{}
	truncated := false
next:
	for _, d := range docs {
		lines, err := d.lines(root)
		if err != nil {
			return nil, err
		}
		width, focus := len(lines), 0
		if opts.Ref == "" {
			width = min(width, 12)
			focus = d.focus(lines)
		}
		for ; width > 0; width /= 2 {
			e := d.excerpt(lines, focus, width)
			e.ID = fmt.Sprintf("E%d", len(r.Results)+1)
			trial, packet := r, p
			trial.Results = append(r.Results, e)
			trial.Omitted--
			trialDocs := append(append([]*document{}, selected...), d)
			summarize(&trial, trialDocs, stats, opts, truncated || width < len(lines))
			packet.Budget.UsedEvidence++
			packet.Budget.UsedBytes += int64(len(e.Text))
			packet.Evidence = append(p.Evidence, contract.Evidence{
				EvidenceID: fmt.Sprintf("span-%d", len(trial.Results)), Kind: "source", Path: e.Path,
				LineStart: e.First, LineEnd: e.Last, Commit: commit, CollectedAt: p.IssuedAt,
				Source: "go/ast", ContentHash: e.ContentHash,
				VerifierStatus: "verified",
			})
			if opts.Packet {
				trial.Packet = &packet
			}
			data, err := trial.render(opts.JSON)
			if err != nil {
				return nil, err
			}
			if len(data) <= opts.Budget {
				r, p, selected = trial, packet, trialDocs
				truncated = truncated || width < len(lines)
				if len(r.Results) == opts.Limit {
					break next
				}
				continue next
			}
			if opts.Ref != "" {
				break
			}
		}
		break // Only emit a prefix of the ranked list.
	}
	if len(r.Results) == 0 {
		return nil, ErrBudget
	}
	if _, err := verify(root.Name(), &p); err != nil {
		return nil, err
	}
	if opts.Packet {
		r.Packet = &p
	}
	return r.render(opts.JSON)
}
