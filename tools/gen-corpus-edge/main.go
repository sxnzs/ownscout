// Command gen-corpus-edge records a wider set of edge cases for hardening the
// ports: every contract-testdata fixture, the subcommand surface, synthesized
// node-envelope graph failures, raw-JSON parse failures, a graph that fails
// evidence verification, and an in-repository ledger rejection.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"ownscout/internal/ledger"
	"ownscout/internal/node"
	"ownscout/internal/nodepacket"
)

// rawEvidenceHash hashes the selected normalized lines exactly as the
// reference does: joined with "\n", plus a final "\n" for non-empty content.
// The line strings are raw bytes, so invalid UTF-8 survives unchanged.
func rawEvidenceHash(lines []string) string {
	selected := strings.Join(lines, "\n")
	if selected != "" {
		selected += "\n"
	}
	sum := sha256.Sum256([]byte(selected))
	return hex.EncodeToString(sum[:])
}

type spec struct {
	name string
	args []string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gen-corpus-edge:", err)
		os.Exit(1)
	}
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found")
		}
		dir = parent
	}
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func bindingFor(data []byte) (string, string, error) {
	packet, violations := nodepacket.DecodeValid(data)
	if len(violations) != 0 {
		return "", "", fmt.Errorf("packet violations: %v", violations)
	}
	binding, err := node.CanonicalPacketBinding(packet)
	return packet.PacketID, binding, err
}

func baseEnvelope(packetID, binding string) map[string]any {
	return map[string]any{
		"schema_version":        "node-envelope-v1",
		"envelope_id":           "envelope-1",
		"packet_id":             packetID,
		"packet_binding_sha256": binding,
		"nodes": []any{
			map[string]any{"node_id": "a", "depends_on": []any{}, "verifier": "evidence.current", "evidence_ids": []any{"evidence-1"}},
			map[string]any{"node_id": "b", "depends_on": []any{"a"}, "verifier": "evidence.current", "evidence_ids": []any{"evidence-1"}},
		},
	}
}

func deepCopy(value map[string]any) map[string]any {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	copied := map[string]any{}
	if err := json.Unmarshal(data, &copied); err != nil {
		panic(err)
	}
	return copied
}

func run() error {
	root, err := moduleRoot()
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "spec", "parity")
	fixtures := filepath.Join(dir, "fixtures")
	edge := filepath.Join(fixtures, "edge")
	if err := os.MkdirAll(edge, 0o755); err != nil {
		return err
	}

	contracts, err := filepath.Glob(filepath.Join(root, "internal", "contract", "testdata", "*.json"))
	if err != nil {
		return err
	}
	contractNames := []string{}
	for _, source := range contracts {
		name := strings.TrimSuffix(filepath.Base(source), ".json")
		data, err := os.ReadFile(source)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(edge, "contract-"+name+".json"), data, 0o644); err != nil {
			return err
		}
		contractNames = append(contractNames, name)
	}

	packetValid, err := os.ReadFile(filepath.Join(fixtures, "packet-valid.json"))
	if err != nil {
		return err
	}
	packetStale, err := os.ReadFile(filepath.Join(fixtures, "packet-stale.json"))
	if err != nil {
		return err
	}
	packetID, binding, err := bindingFor(packetValid)
	if err != nil {
		return err
	}

	cases := []spec{}
	for _, name := range contractNames {
		packet := "fixtures/edge/contract-" + name + ".json"
		cases = append(cases,
			spec{"contract-edge-" + name + "-human", []string{"contract", "validate", "--packet", packet}},
			spec{"contract-edge-" + name + "-json", []string{"contract", "validate", "--packet", packet, "--json"}},
		)
	}

	cases = append(cases,
		spec{"contract-no-subcommand", []string{"contract"}},
		spec{"contract-unknown-subcommand", []string{"contract", "bogus"}},
		spec{"contract-validate-no-value", []string{"contract", "validate", "--packet"}},
		spec{"contract-validate-extra-arg", []string{"contract", "validate", "--packet", "fixtures/edge/contract-valid.json", "extra"}},
		spec{"evidence-no-subcommand", []string{"evidence"}},
		spec{"evidence-unknown-subcommand", []string{"evidence", "bogus"}},
		spec{"evidence-missing-packet", []string{"evidence", "verify", "--repo", "fixtures/repo"}},
		spec{"node-no-subcommand", []string{"node"}},
		spec{"node-unknown-subcommand", []string{"node", "bogus"}},
	)

	validEnvelope := baseEnvelope(packetID, binding)
	mutations := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"duplicate-id", func(env map[string]any) {
			env["nodes"].([]any)[1].(map[string]any)["node_id"] = "a"
		}},
		{"missing-dependency", func(env map[string]any) {
			env["nodes"].([]any)[1].(map[string]any)["depends_on"] = []any{"absent"}
		}},
		{"self-dependency", func(env map[string]any) {
			env["nodes"].([]any)[0].(map[string]any)["depends_on"] = []any{"a"}
		}},
		{"cycle", func(env map[string]any) {
			env["nodes"].([]any)[0].(map[string]any)["depends_on"] = []any{"b"}
		}},
		{"empty-nodes", func(env map[string]any) { env["nodes"] = []any{} }},
		{"unknown-verifier", func(env map[string]any) {
			env["nodes"].([]any)[0].(map[string]any)["verifier"] = "git.current"
		}},
		{"unknown-evidence", func(env map[string]any) {
			env["nodes"].([]any)[0].(map[string]any)["evidence_ids"] = []any{"evidence-999"}
		}},
		{"wrong-binding", func(env map[string]any) { env["packet_binding_sha256"] = strings.Repeat("0", 64) }},
		{"wrong-schema", func(env map[string]any) { env["schema_version"] = "node-envelope-v2" }},
		{"wrong-packet-id", func(env map[string]any) { env["packet_id"] = "packet-999" }},
		{"nodes-not-array", func(env map[string]any) { env["nodes"] = "nope" }},
		{"null-node-id", func(env map[string]any) { env["nodes"].([]any)[0].(map[string]any)["node_id"] = nil }},
		// Identifiers are validated: 1-128 bytes, alphanumeric with "._-:"
		// allowed after the first character.
		{"identifier-bad-char", func(env map[string]any) { env["envelope_id"] = "env%lope-1" }},
		{"identifier-leading", func(env map[string]any) { env["envelope_id"] = "-env-1" }},
		{"identifier-too-long", func(env map[string]any) { env["envelope_id"] = strings.Repeat("e", 129) }},
		{"identifier-node-id", func(env map[string]any) {
			env["nodes"].([]any)[0].(map[string]any)["node_id"] = "no%de"
		}},
		{"unknown-field", func(env map[string]any) { env["extra"] = true }},
		{"duplicate-key", func(env map[string]any) {}},
		{"trailing-json", func(env map[string]any) {}},
	}
	for _, mutation := range mutations {
		env := deepCopy(validEnvelope)
		mutation.mutate(env)
		data, err := json.Marshal(env)
		if err != nil {
			return err
		}
		text := string(data)
		if mutation.name == "duplicate-key" {
			text = strings.Replace(text, "{", "{\"envelope_id\":\"dup\",", 1)
		}
		if mutation.name == "trailing-json" {
			text += "{}"
		}
		path := filepath.Join(edge, "envelope-"+mutation.name+".json")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return err
		}
		args := []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-valid.json",
			"--envelope", "fixtures/edge/envelope-" + mutation.name + ".json", "--ledger", "ledger.jsonl"}
		cases = append(cases,
			spec{"node-edge-" + mutation.name + "-human", args},
			spec{"node-edge-" + mutation.name + "-json", append(append([]string{}, args...), "--json")},
		)
	}

	packetBase := map[string]any{}
	if err := json.Unmarshal(packetValid, &packetBase); err != nil {
		return err
	}
	evidenceVariants := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"escape", func(p map[string]any) {
			p["evidence"].([]any)[0].(map[string]any)["path"] = "../outside.txt"
		}},
		{"missing", func(p map[string]any) {
			p["evidence"].([]any)[0].(map[string]any)["path"] = "absent.txt"
		}},
		{"range", func(p map[string]any) {
			item := p["evidence"].([]any)[0].(map[string]any)
			item["line_start"] = 9000
			item["line_end"] = 9001
		}},
		{"null-outcome", func(p map[string]any) { p["outcome"] = nil }},
		{"evidence-object", func(p map[string]any) { p["evidence"] = map[string]any{} }},
	}
	for _, variant := range evidenceVariants {
		payload := deepCopy(packetBase)
		variant.mutate(payload)
		if err := writeJSON(filepath.Join(edge, "packet-"+variant.name+".json"), payload); err != nil {
			return err
		}
		args := []string{"evidence", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/edge/packet-" + variant.name + ".json"}
		cases = append(cases,
			spec{"evidence-edge-" + variant.name + "-human", args},
			spec{"evidence-edge-" + variant.name + "-json", append(append([]string{}, args...), "--json")},
		)
	}

	nonUTF8 := bytes.Replace(packetValid, []byte("\"packet-001\""), []byte("\"packet-\xff01\""), 1)
	if err := os.WriteFile(filepath.Join(edge, "packet-nonutf8.json"), nonUTF8, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(edge, "ledger-garbage.jsonl"), []byte("not a ledger record\n"), 0o644); err != nil {
		return err
	}

	// Evidence shapes the ports must reproduce byte-for-byte: hashing operates
	// on raw file bytes (not lossily decoded text), CRLF is normalized only at
	// line boundaries, a single empty line hashes the empty string, and
	// evidence files have no size limit. binary.txt pairs invalid UTF-8 with
	// CRLF terminators and an unterminated tail; blank.txt isolates the
	// single-empty-line rule; oversize.txt crosses 1 MiB.
	repoDir := filepath.Join(fixtures, "repo")
	binaryContent := "ascii line\n" + "binary \xff\xfe line\r\n" + "utf8 héllo 🎉\r\n" + "tail \x80"
	if err := os.WriteFile(filepath.Join(repoDir, "binary.txt"), []byte(binaryContent), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(repoDir, "blank.txt"), []byte("a\n\nb\n"), 0o644); err != nil {
		return err
	}
	oversize := strings.Builder{}
	oversizeLines := []string{}
	for oversize.Len() <= (1 << 20) {
		oversizeLines = append(oversizeLines, fmt.Sprintf("oversize line %06d: %s", len(oversizeLines)+1, strings.Repeat("0123456789abcdef", 4)))
		oversize.WriteString(oversizeLines[len(oversizeLines)-1] + "\n")
	}
	if err := os.WriteFile(filepath.Join(repoDir, "oversize.txt"), []byte(oversize.String()), 0o644); err != nil {
		return err
	}
	evidenceShapes := []struct {
		name      string
		path      string
		lines     []string
		lineStart int
		lineEnd   int
	}{
		{"binary", "binary.txt", []string{"ascii line", "binary \xff\xfe line", "utf8 héllo 🎉", "tail \x80"}, 1, 4},
		{"binary-range", "binary.txt", nil, 9000, 9001},
		{"blank-single", "blank.txt", []string{""}, 2, 2},
		{"blank-pair", "blank.txt", []string{"", "b"}, 2, 3},
		{"oversize", "oversize.txt", oversizeLines[:2], 1, 2},
	}
	for _, shape := range evidenceShapes {
		payload := deepCopy(packetBase)
		item := payload["evidence"].([]any)[0].(map[string]any)
		item["path"] = shape.path
		item["content_hash"] = "sha256:" + strings.Repeat("ab", 32)
		item["line_start"] = shape.lineStart
		item["line_end"] = shape.lineEnd
		if shape.lines != nil {
			item["content_hash"] = "sha256:" + rawEvidenceHash(shape.lines)
		}
		if err := writeJSON(filepath.Join(edge, "packet-evidence-shape-"+shape.name+".json"), payload); err != nil {
			return err
		}
		args := []string{"evidence", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/edge/packet-evidence-shape-" + shape.name + ".json"}
		cases = append(cases,
			spec{"evidence-edge-shape-" + shape.name + "-human", args},
			spec{"evidence-edge-shape-" + shape.name + "-json", append(append([]string{}, args...), "--json")},
		)
	}
	// Anchor re-resolution (evidence verify --relocate). drift.txt records a
	// fingerprint that belongs three lines below the cited span, so the failure
	// can name where the content went; shrink.txt cites a range past the end of
	// a file that lost lines; oversize.txt is far too large to cover within the
	// relocation byte budget, so the search has to admit that it stopped rather
	// than claim the content is absent.
	driftLines := []string{"one", "two", "three", "four", "five", "six"}
	if err := os.WriteFile(filepath.Join(repoDir, "drift.txt"), []byte(strings.Join(driftLines, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	shrinkLines := []string{"kept", "alpha", "beta"}
	if err := os.WriteFile(filepath.Join(repoDir, "shrink.txt"), []byte(strings.Join(shrinkLines, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	// A final line with no terminator that ends in "\r": the "\r" is content,
	// not a terminator, because there is no "\n" for it to terminate. A
	// relocation path that strips it would hash this window differently from
	// the verification path and claim a false location.
	if err := os.WriteFile(filepath.Join(repoDir, "trailcr.txt"), []byte("one\ntwo\nthree\r"), 0o644); err != nil {
		return err
	}
	relocations := []struct {
		name      string
		path      string
		lines     []string // recorded fingerprint; nil records an absent hash
		lineStart int
		lineEnd   int
	}{
		{"moved", "drift.txt", driftLines[3:5], 1, 2},
		{"gone", "drift.txt", nil, 1, 2},
		{"shrink", "shrink.txt", shrinkLines[1:3], 9000, 9001},
		{"budget", "oversize.txt", nil, 1, 20},
		{"trailcr", "trailcr.txt", []string{"three\r"}, 1, 1},
	}
	for _, relocation := range relocations {
		payload := deepCopy(packetBase)
		item := payload["evidence"].([]any)[0].(map[string]any)
		item["path"] = relocation.path
		item["content_hash"] = "sha256:" + strings.Repeat("ab", 32)
		item["line_start"] = relocation.lineStart
		item["line_end"] = relocation.lineEnd
		if relocation.lines != nil {
			item["content_hash"] = "sha256:" + rawEvidenceHash(relocation.lines)
		}
		file := "packet-evidence-relocate-" + relocation.name + ".json"
		if err := writeJSON(filepath.Join(edge, file), payload); err != nil {
			return err
		}
		base := []string{"evidence", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/edge/" + file}
		cases = append(cases,
			spec{"evidence-edge-relocate-" + relocation.name + "-human", append(append([]string{}, base...), "--relocate")},
			spec{"evidence-edge-relocate-" + relocation.name + "-json", append(append([]string{}, base...), "--relocate", "--json")},
		)
	}
	cases = append(cases,
		// The same packet without the flag, so the flag is provably the only
		// difference between the two renderings.
		spec{"evidence-edge-relocate-off-human", []string{"evidence", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/edge/packet-evidence-relocate-moved.json"}},
		// --relocate belongs to evidence verify alone.
		spec{"contract-edge-relocate-unknown-flag-human", []string{"contract", "validate", "--packet", "fixtures/packet-valid.json", "--relocate"}},
		spec{"contract-edge-relocate-unknown-flag-json", []string{"contract", "validate", "--packet", "fixtures/packet-valid.json", "--relocate", "--json"}},
	)
	// Unknown-field reporting. Two independent behaviours are pinned here: the
	// field name is quoted exactly as Go's %q quotes it (so a control byte is
	// \xNN, not a raw byte or a host-language escape, and a printable non-ASCII
	// rune is kept), and the error reported is the first one in document order,
	// including inside a nested object. Go marshals map keys in sorted order, so
	// the unknown field's name alone decides whether it precedes or follows the
	// badly typed field.
	unknownNames := []struct {
		name string
		key  string
	}{
		{"specials", "a\"b\\c\td\ne\x7ff"},
		{"controls", "x\x01y\x1fz\rw"},
		{"nonascii", "héllo🎉\u00a0\u2028"},
		// A non-printable rune above U+FFFF, which Go's %q renders with the
		// eight-digit \U form rather than \u.
		{"astral", "astral\U0010FFFEend"},
	}
	for _, unknown := range unknownNames {
		payload := deepCopy(packetBase)
		payload[unknown.key] = 1
		file := "packet-edge-unknown-" + unknown.name + ".json"
		if err := writeJSON(filepath.Join(edge, file), payload); err != nil {
			return err
		}
		args := []string{"contract", "validate", "--packet", "fixtures/edge/" + file}
		cases = append(cases,
			spec{"contract-edge-unknown-" + unknown.name + "-human", args},
			spec{"contract-edge-unknown-" + unknown.name + "-json", append(append([]string{}, args...), "--json")},
		)
	}
	for _, order := range []struct {
		name  string
		field string
	}{
		{"unknown-first", "aaa_unknown"},
		{"unknown-last", "zzz_unknown"},
	} {
		payload := deepCopy(packetBase)
		payload["budget"] = map[string]any{
			"max_evidence":  "notanint",
			"used_evidence": 1,
			"max_bytes":     1000,
			"used_bytes":    12,
			order.field:     1,
		}
		file := "packet-edge-precedence-" + order.name + ".json"
		if err := writeJSON(filepath.Join(edge, file), payload); err != nil {
			return err
		}
		args := []string{"contract", "validate", "--packet", "fixtures/edge/" + file}
		cases = append(cases,
			spec{"contract-edge-precedence-" + order.name + "-human", args},
			spec{"contract-edge-precedence-" + order.name + "-json", append(append([]string{}, args...), "--json")},
		)
	}
	// Shapes the single strict decoder rejects at the boundary on every command:
	// a case-folded field name, an invalid UTF-8 byte inside a field name, and a
	// null element in the evidence array. They once slipped through
	// encoding/json's defaults; since the decoder unification all four command
	// surfaces reject them identically.
	caseTop := deepCopy(packetBase)
	caseTop["SCHEMA_VERSION"] = caseTop["schema_version"]
	delete(caseTop, "schema_version")
	if err := writeJSON(filepath.Join(edge, "packet-edge-case-top.json"), caseTop); err != nil {
		return err
	}
	caseNested := deepCopy(packetBase)
	firstEvidence := caseNested["evidence"].([]any)[0].(map[string]any)
	firstEvidence["LINE_START"] = firstEvidence["line_start"]
	delete(firstEvidence, "line_start")
	if err := writeJSON(filepath.Join(edge, "packet-edge-case-nested.json"), caseNested); err != nil {
		return err
	}
	nullElement := deepCopy(packetBase)
	nullElement["evidence"] = []any{nil}
	if err := writeJSON(filepath.Join(edge, "packet-edge-null-evidence-element.json"), nullElement); err != nil {
		return err
	}
	// writeJSON marshals a Go string, which would replace the invalid bytes with
	// U+FFFD; the fixture has to be written raw. "\xf0\x9f" is a truncated
	// four-byte sequence, so the reference emits one U+FFFD per byte.
	encoded, err := json.Marshal(packetBase)
	if err != nil {
		return err
	}
	rawUTF8 := append([]byte("{\"\xf0\x9f\":1,"), encoded[1:]...)
	if err := os.WriteFile(filepath.Join(edge, "packet-edge-unknown-badutf8.json"), rawUTF8, 0o644); err != nil {
		return err
	}
	for _, extra := range []string{"case-top", "case-nested", "null-evidence-element", "unknown-badutf8"} {
		args := []string{"contract", "validate", "--packet", "fixtures/edge/packet-edge-" + extra + ".json"}
		cases = append(cases,
			spec{"contract-edge-" + extra + "-human", args},
			spec{"contract-edge-" + extra + "-json", append(append([]string{}, args...), "--json")},
		)
	}
	// The strict decoder is exact-only on every command: a case-folded field
	// name is a hard decode failure, not a match. node verify's surface is
	// pinned here too so a port cannot fold leniency back in on any path.
	nodeCase := []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/edge/packet-edge-case-top.json",
		"--envelope", "fixtures/envelope-valid.json"}
	cases = append(cases,
		spec{"node-edge-case-exact-only-human", append(append([]string{}, nodeCase...), "--ledger", "ledger.jsonl")},
		spec{"node-edge-case-exact-only-json", append(append([]string{}, nodeCase...), "--ledger", "ledger.jsonl", "--json")},
	)
	// Duplicate keys, explicit null fields and invalid UTF-8 bytes are all hard
	// decode failures under the strict decoder every command shares.
	marshalledPacket, err := json.Marshal(packetBase)
	if err != nil {
		return err
	}
	nodeStrict := []struct {
		name string
		data []byte
	}{
		{"duplicate-key", append([]byte("{\"packet_id\":\"dup\","), marshalledPacket[1:]...)},
		{"badutf8", bytes.Replace(marshalledPacket, []byte("\"packet-1\""), []byte("\"pack\xffet\""), 1)},
	}
	nullField := deepCopy(packetBase)
	nullField["issued_at"] = nil
	nullFieldData, err := json.Marshal(nullField)
	if err != nil {
		return err
	}
	nodeStrict = append(nodeStrict, struct {
		name string
		data []byte
	}{"null-field", nullFieldData})
	for _, variant := range nodeStrict {
		file := "packet-edge-node-" + variant.name + ".json"
		if err := os.WriteFile(filepath.Join(edge, file), variant.data, 0o644); err != nil {
			return err
		}
		args := []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/edge/" + file,
			"--envelope", "fixtures/envelope-valid.json", "--ledger", "ledger.jsonl"}
		cases = append(cases,
			spec{"node-edge-strict-" + variant.name + "-human", args},
			spec{"node-edge-strict-" + variant.name + "-json", append(append([]string{}, args...), "--json")},
		)
	}
	// A lone surrogate escape is a hard decode failure; encoding/json would
	// have substituted U+FFFD and accepted it.
	surrogate, err := json.Marshal(packetBase)
	if err != nil {
		return err
	}
	surrogate = bytes.Replace(surrogate, []byte("\"packet-1\""), []byte("\"\\uD800\""), 1)
	if err := os.WriteFile(filepath.Join(edge, "packet-edge-surrogate-escape.json"), surrogate, 0o644); err != nil {
		return err
	}
	cases = append(cases,
		spec{"contract-edge-surrogate-escape-human", []string{"contract", "validate", "--packet", "fixtures/edge/packet-edge-surrogate-escape.json"}},
		spec{"contract-edge-surrogate-escape-json", []string{"contract", "validate", "--packet", "fixtures/edge/packet-edge-surrogate-escape.json", "--json"}},
	)
	cases = append(cases,
		// The reference checks node verify's four paths in a fixed order and
		// reports the first one missing, and its usage errors honour --json.
		// Neither was covered until a port was found diverging on both.
		spec{"node-edge-missing-flags-human", []string{"node", "verify"}},
		spec{"node-edge-missing-flags-json", []string{"node", "verify", "--json"}},
		spec{"node-edge-missing-flags-partial-json", []string{"node", "verify", "--json", "--repo", "fixtures/repo"}},
		spec{"node-edge-unknown-flag-json", []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-valid.json", "--envelope", "fixtures/envelope-valid.json", "--ledger", "ledger.jsonl", "--bogus", "--json"}},
	)
	// node bind exposes the canonical packet binding so an envelope can be
	// produced without importing internal/node. Cases cover the strict decode
	// boundary (duplicate key), the contract path (violations, exit 1), a
	// usage error, and both renderings of success.
	cases = append(cases,
		spec{"node-edge-bind-human", []string{"node", "bind", "--packet", "fixtures/packet-valid.json"}},
		spec{"node-edge-bind-json", []string{"node", "bind", "--packet", "fixtures/packet-valid.json", "--json"}},
		spec{"node-edge-bind-contract-fail-human", []string{"node", "bind", "--packet", "fixtures/edge/contract-invalid-schema.json"}},
		spec{"node-edge-bind-decode-fail-json", []string{"node", "bind", "--packet", "fixtures/edge/packet-edge-node-duplicate-key.json", "--json"}},
		spec{"node-edge-bind-missing-flag-human", []string{"node", "bind"}},
		// bind's decode errors must stay generic — no packet values leak.
		spec{"node-edge-bind-unknown-field-json", []string{"node", "bind", "--packet", "fixtures/edge/packet-edge-unknown-specials.json", "--json"}},
	)
	// ledger verify audits the hash chain read-only: no lock, no repository,
	// no file creation. Cases cover a valid seed ledger, a corrupt one (exit
	// 1) and a missing file (exit 2).
	cases = append(cases,
		spec{"ledger-edge-verify-human", []string{"ledger", "verify", "--ledger", "fixtures/edge/ledger-seed.jsonl"}},
		spec{"ledger-edge-verify-json", []string{"ledger", "verify", "--ledger", "fixtures/edge/ledger-seed.jsonl", "--json"}},
		spec{"ledger-edge-verify-garbage-human", []string{"ledger", "verify", "--ledger", "fixtures/edge/ledger-garbage.jsonl"}},
		spec{"ledger-edge-verify-garbage-json", []string{"ledger", "verify", "--ledger", "fixtures/edge/ledger-garbage.jsonl", "--json"}},
		spec{"ledger-edge-verify-absent-json", []string{"ledger", "verify", "--ledger", "fixtures/edge/ledger-absent.jsonl", "--json"}},
		spec{"ledger-edge-verify-dir-json", []string{"ledger", "verify", "--ledger", "fixtures/repo", "--json"}},
		spec{"ledger-edge-no-subcommand", []string{"ledger"}},
		spec{"ledger-edge-unknown-subcommand", []string{"ledger", "bogus"}},
	)
	// node verify --relocate: the failure details gain the evidence issue
	// lines with their relocation clauses; without the flag nothing changes.
	relocateData, err := os.ReadFile(filepath.Join(edge, "packet-evidence-relocate-moved.json"))
	if err != nil {
		return err
	}
	relocateID, relocateBinding, err := bindingFor(relocateData)
	if err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(edge, "envelope-relocate-moved.json"), baseEnvelope(relocateID, relocateBinding)); err != nil {
		return err
	}
	relocateNode := []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/edge/packet-evidence-relocate-moved.json",
		"--envelope", "fixtures/edge/envelope-relocate-moved.json", "--ledger", "ledger.jsonl"}
	cases = append(cases,
		spec{"node-edge-relocate-off-human", relocateNode},
		spec{"node-edge-relocate-off-json", append(append([]string{}, relocateNode...), "--json")},
		spec{"node-edge-relocate-on-human", append(append([]string{}, relocateNode...), "--relocate")},
		spec{"node-edge-relocate-on-json", append(append([]string{}, relocateNode...), "--relocate", "--json")},
	)

	cases = append(cases,
		spec{"contract-edge-nonutf8-human", []string{"contract", "validate", "--packet", "fixtures/edge/packet-nonutf8.json"}},
		spec{"contract-edge-nonutf8-json", []string{"contract", "validate", "--packet", "fixtures/edge/packet-nonutf8.json", "--json"}},
		spec{"evidence-edge-repo-is-file-human", []string{"evidence", "verify", "--repo", "fixtures/repo/notes.txt", "--packet", "fixtures/packet-valid.json"}},
		spec{"evidence-edge-repo-is-file-json", []string{"evidence", "verify", "--repo", "fixtures/repo/notes.txt", "--packet", "fixtures/packet-valid.json", "--json"}},
		// A directory where a file is expected surfaces the OS error text on
		// every command, not a generic read failure.
		spec{"contract-edge-packet-is-dir-human", []string{"contract", "validate", "--packet", "fixtures/repo"}},
		spec{"evidence-edge-packet-is-dir-json", []string{"evidence", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/repo", "--json"}},
		spec{"node-edge-packet-is-dir-json", []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/repo", "--envelope", "fixtures/envelope-valid.json", "--ledger", "ledger.jsonl", "--json"}},
		spec{"node-edge-envelope-is-dir-json", []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-valid.json", "--envelope", "fixtures/repo", "--ledger", "ledger.jsonl", "--json"}},
		spec{"node-edge-bind-packet-is-dir-json", []string{"node", "bind", "--packet", "fixtures/repo", "--json"}},
		// A bad repository on the node path is a repository error, not a
		// mislabeled ledger-open failure: the repo resolves before the ledger
		// opens it.
		spec{"node-edge-repo-missing-json", []string{"node", "verify", "--repo", "fixtures/repo-missing", "--packet", "fixtures/packet-valid.json", "--envelope", "fixtures/envelope-valid.json", "--ledger", "ledger.jsonl", "--json"}},
		spec{"node-edge-repo-is-file-json", []string{"node", "verify", "--repo", "fixtures/repo/notes.txt", "--packet", "fixtures/packet-valid.json", "--envelope", "fixtures/envelope-valid.json", "--ledger", "ledger.jsonl", "--json"}},
		spec{"node-edge-ledger-garbage-human", []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-valid.json", "--envelope", "fixtures/envelope-valid.json", "--ledger", "fixtures/edge/ledger-garbage.jsonl"}},
		spec{"node-edge-ledger-garbage-json", []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-valid.json", "--envelope", "fixtures/envelope-valid.json", "--ledger", "fixtures/edge/ledger-garbage.jsonl", "--json"}},
	)

	staleID, staleBinding, err := bindingFor(packetStale)
	if err != nil {
		return err
	}
	staleEnvelope := baseEnvelope(staleID, staleBinding)
	if err := writeJSON(filepath.Join(edge, "envelope-stale-evidence.json"), staleEnvelope); err != nil {
		return err
	}
	staleArgs := []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-stale.json",
		"--envelope", "fixtures/edge/envelope-stale-evidence.json"}
	cases = append(cases,
		spec{"node-edge-stale-evidence-human", append(append([]string{}, staleArgs...), "--ledger", "ledger.jsonl")},
		spec{"node-edge-stale-evidence-json", append(append([]string{}, staleArgs...), "--ledger", "ledger.jsonl", "--json")},
		spec{"node-edge-ledger-in-repo-human", []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-valid.json",
			"--envelope", "fixtures/envelope-valid.json", "--ledger", "fixtures/repo/ledger.jsonl"}},
		spec{"node-edge-ledger-in-repo-json", []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-valid.json",
			"--envelope", "fixtures/envelope-valid.json", "--ledger", "fixtures/repo/ledger.jsonl", "--json"}},
	)

	bin := filepath.Join(os.TempDir(), "ownscout-gen-corpus-edge")
	build := exec.Command("go", "build", "-o", bin, "./cmd/ownscout")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		return fmt.Errorf("build: %v: %s", err, out)
	}

	ledger := filepath.Join(dir, "ledger.jsonl")
	recorded := make([]map[string]any, 0, len(cases))
	for _, item := range cases {
		os.Remove(ledger)
		command := exec.Command(bin, item.args...)
		command.Dir = dir
		var out bytes.Buffer
		command.Stdout = &out
		command.Stderr = &out
		exitCode := 0
		if err := command.Run(); err != nil {
			exitErr, ok := err.(*exec.ExitError)
			if !ok {
				return fmt.Errorf("%s: %v", item.name, err)
			}
			exitCode = exitErr.ExitCode()
		}
		entry := map[string]any{
			"name":     item.name,
			"args":     item.args,
			"exitCode": exitCode,
			"stdout":   normalize(out.String(), dir, repoDir, bin),
		}
		if data, err := os.ReadFile(ledger); err == nil {
			entry["files"] = map[string]any{"ledger.jsonl": normalize(string(data), dir, repoDir, bin)}
			os.Remove(ledger)
		}
		recorded = append(recorded, entry)
	}

	// Ledger append: the second record must chain to the first. The seed fixture
	// is restored after recording so every harness run starts from one record.
	seedPath := filepath.Join(edge, "ledger-seed.jsonl")
	os.Remove(seedPath)
	seedArgs := []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-valid.json",
		"--envelope", "fixtures/envelope-valid.json", "--ledger", "fixtures/edge/ledger-seed.jsonl"}
	seedRun := exec.Command(bin, seedArgs...)
	seedRun.Dir = dir
	if out, err := seedRun.CombinedOutput(); err != nil {
		return fmt.Errorf("ledger seed: %v: %s", err, out)
	}
	seed, err := os.ReadFile(seedPath)
	if err != nil {
		return err
	}
	// A ledger is validated when it is opened: the record hash is recomputed, the
	// sequence is checked, the previous-hash chain is walked and the field names
	// must be canonical. Each forged variant changes exactly one value of the seed
	// record in place, so the fixture stays canonical in every other respect and
	// the case is about the rule it names rather than about key order.
	seedLine := strings.TrimRight(string(seed), "\n")
	var seedRecord map[string]any
	if err := json.Unmarshal([]byte(seedLine), &seedRecord); err != nil {
		return err
	}
	status := ""
	if results, ok := seedRecord["node_results"].([]any); ok && len(results) > 0 {
		if first, ok := results[0].(map[string]any); ok {
			status, _ = first["status"].(string)
		}
	}
	forged := []struct {
		name string
		key  string
		old  any
		new  any
	}{
		{"record-hash", "record_hash", seedRecord["record_hash"], strings.Repeat("0", 64)},
		{"prev", "prev_record_hash", seedRecord["prev_record_hash"], strings.Repeat("f", 64)},
		{"envelope", "envelope_sha256", seedRecord["envelope_sha256"], strings.Repeat("1", 64)},
		{"schema", "schema_version", seedRecord["schema_version"], "WRONG"},
		{"seq", "seq", seedRecord["seq"], 99},
		{"status", "status", status, "bogus"},
	}
	ledgers := map[string]string{}
	for _, variant := range forged {
		oldJSON, _ := json.Marshal(variant.old)
		newJSON, _ := json.Marshal(variant.new)
		from := "\"" + variant.key + "\":" + string(oldJSON)
		to := "\"" + variant.key + "\":" + string(newJSON)
		if !strings.Contains(seedLine, from) {
			return fmt.Errorf("forged ledger %s: %q not found in the seed record", variant.name, from)
		}
		ledgers[variant.name] = strings.Replace(seedLine, from, to, 1) + "\n"
	}
	foldedLedger := strings.Replace(seedLine, "\"schema_version\":", "\"SCHEMA_VERSION\":", 1)
	if foldedLedger == seedLine {
		return fmt.Errorf("forged ledger folded: schema_version not found in the seed record")
	}
	ledgers["folded"] = foldedLedger + "\n"

	// The reference rejects all seven, so recording them never appends to a
	// fixture. They are recorded here rather than queued in cases because the
	// main recording loop has already run.
	for _, name := range []string{"record-hash", "prev", "envelope", "schema", "seq", "status", "folded"} {
		file := "ledger-forged-" + name + ".jsonl"
		if err := os.WriteFile(filepath.Join(edge, file), []byte(ledgers[name]), 0o644); err != nil {
			return err
		}
		args := []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-valid.json",
			"--envelope", "fixtures/envelope-valid.json", "--ledger", "fixtures/edge/" + file}
		for _, mode := range []struct {
			suffix string
			extra  []string
		}{{"human", nil}, {"json", []string{"--json"}}} {
			caseArgs := append(append([]string{}, args...), mode.extra...)
			command := exec.Command(bin, caseArgs...)
			command.Dir = dir
			var out bytes.Buffer
			command.Stdout = &out
			command.Stderr = &out
			exitCode := 0
			if err := command.Run(); err != nil {
				exitErr, ok := err.(*exec.ExitError)
				if !ok {
					return fmt.Errorf("ledger-forged-%s-%s: %v", name, mode.suffix, err)
				}
				exitCode = exitErr.ExitCode()
			}
			recorded = append(recorded, map[string]any{
				"name":     "node-edge-ledger-forged-" + name + "-" + mode.suffix,
				"args":     caseArgs,
				"exitCode": exitCode,
				"stdout":   normalize(out.String(), dir, repoDir, bin),
			})
		}
	}
	// Structural rejections in the ledger's JSON walk: duplicate keys (flat and
	// nested inside an arbitrary value), unknown and case-folded field names,
	// non-object records, trailing data, a missing final LF, blank lines,
	// node_results shape errors and per-result rule failures. Each fixture is
	// the seed record with one edit, so the case is about the rule it names.
	// No other corpus case reaches these branches, which is exactly how a port
	// could skip them and still pass.
	editSeed := func(name, from, to string) (string, error) {
		if !strings.Contains(seedLine, from) {
			return "", fmt.Errorf("ledger shape %s: %q not found in the seed record", name, from)
		}
		return strings.Replace(seedLine, from, to, 1) + "\n", nil
	}
	seqNum := int(seedRecord["seq"].(float64))
	resultsAt := strings.Index(seedLine, "\"node_results\":[")
	if resultsAt < 0 {
		return fmt.Errorf("ledger shape: node_results not found in the seed record")
	}
	ownscoutVersion, _ := seedRecord["ownscout_version"].(string)
	shapes := []struct {
		name string
		line func() (string, error)
	}{
		{"dup-key", func() (string, error) {
			return editSeed("dup-key", fmt.Sprintf("\"seq\":%d", seqNum),
				fmt.Sprintf("\"seq\":%d,\"seq\":%d", seqNum, seqNum))
		}},
		{"dup-key-nested", func() (string, error) {
			return editSeed("dup-key-nested", "\"ownscout_version\":\""+ownscoutVersion+"\"",
				"\"ownscout_version\":{\"a\":1,\"a\":2}")
		}},
		{"dup-key-in-array", func() (string, error) {
			// The only shape that reaches the array arm of the value walker:
			// an array value recursing through objects, one holding a
			// duplicate key the walker must name before the typed decode runs.
			return editSeed("dup-key-in-array", "\"ownscout_version\":\""+ownscoutVersion+"\"",
				"\"ownscout_version\":[1,{\"b\":2},{\"c\":3,\"c\":4}]")
		}},
		{"unknown-field", func() (string, error) {
			return strings.TrimSuffix(seedLine, "}") + ",\"bogus\":1}\n", nil
		}},
		{"folded-node-id", func() (string, error) {
			return editSeed("folded-node-id", "\"node_id\":\"", "\"NODE_ID\":\"")
		}},
		{"not-object", func() (string, error) { return "[1,2]\n", nil }},
		{"trailing", func() (string, error) { return seedLine + " {}\n", nil }},
		{"no-newline", func() (string, error) { return seedLine, nil }},
		{"blank-line", func() (string, error) { return seedLine + "\n\n", nil }},
		{"node-results-object", func() (string, error) {
			return seedLine[:resultsAt] + "\"node_results\":{}}\n", nil
		}},
		{"node-result-scalar", func() (string, error) {
			return seedLine[:resultsAt] + "\"node_results\":[7]}\n", nil
		}},
		{"seq-string", func() (string, error) {
			return editSeed("seq-string", fmt.Sprintf("\"seq\":%d", seqNum), "\"seq\":\"1\"")
		}},
		{"hash-length", func() (string, error) {
			// record_hash, not prev: prev's format check is shadowed by the
			// chain check (any malformed prev already mismatches the expected
			// value), so the length rule is only reachable on record_hash.
			recordHash, _ := seedRecord["record_hash"].(string)
			return editSeed("hash-length", "\"record_hash\":\""+recordHash+"\"",
				"\"record_hash\":\""+strings.Repeat("f", len(recordHash)-1)+"\"")
		}},
		{"dup-node-id", func() (string, error) {
			end := strings.LastIndex(seedLine, "]")
			result := seedLine[resultsAt+len("\"node_results\":[") : end]
			return seedLine[:resultsAt] + "\"node_results\":[" + result + "," + result + seedLine[end:] + "\n", nil
		}},
	}
	for _, shape := range shapes {
		line, err := shape.line()
		if err != nil {
			return err
		}
		file := "fixtures/edge/ledger-shape-" + shape.name + ".jsonl"
		if err := os.WriteFile(filepath.Join(dir, file), []byte(line), 0o644); err != nil {
			return err
		}
		ledgerArgs := []string{"ledger", "verify", "--ledger", file}
		for _, mode := range []struct {
			suffix string
			extra  []string
		}{{"human", nil}, {"json", []string{"--json"}}} {
			caseArgs := append(append([]string{}, ledgerArgs...), mode.extra...)
			command := exec.Command(bin, caseArgs...)
			command.Dir = dir
			var out bytes.Buffer
			command.Stdout = &out
			command.Stderr = &out
			exitCode := 0
			if err := command.Run(); err != nil {
				exitErr, ok := err.(*exec.ExitError)
				if !ok {
					return fmt.Errorf("ledger-edge-shape-%s-%s: %v", shape.name, mode.suffix, err)
				}
				exitCode = exitErr.ExitCode()
			}
			recorded = append(recorded, map[string]any{
				"name":     "ledger-edge-shape-" + shape.name + "-" + mode.suffix,
				"args":     caseArgs,
				"exitCode": exitCode,
				"stdout":   normalize(out.String(), dir, repoDir, bin),
			})
		}
	}
	// Node verify summarises Open's validation failure without naming the rule;
	// two representative shapes pin that mapping for the walker's rejections.
	for _, name := range []string{"dup-key", "not-object"} {
		file := "fixtures/edge/ledger-shape-" + name + ".jsonl"
		args := []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-valid.json",
			"--envelope", "fixtures/envelope-valid.json", "--ledger", file}
		for _, mode := range []struct {
			suffix string
			extra  []string
		}{{"human", nil}, {"json", []string{"--json"}}} {
			caseArgs := append(append([]string{}, args...), mode.extra...)
			command := exec.Command(bin, caseArgs...)
			command.Dir = dir
			var out bytes.Buffer
			command.Stdout = &out
			command.Stderr = &out
			exitCode := 0
			if err := command.Run(); err != nil {
				exitErr, ok := err.(*exec.ExitError)
				if !ok {
					return fmt.Errorf("node-edge-ledger-shape-%s-%s: %v", name, mode.suffix, err)
				}
				exitCode = exitErr.ExitCode()
			}
			recorded = append(recorded, map[string]any{
				"name":     "node-edge-ledger-shape-" + name + "-" + mode.suffix,
				"args":     caseArgs,
				"exitCode": exitCode,
				"stdout":   normalize(out.String(), dir, repoDir, bin),
			})
		}
	}

	// A ledger past the size cap: node verify must name the rotation path
	// rather than a bare open failure, and ledger verify reports the bound
	// without reading past it. The repeated seed line need not validate — the
	// size check fires first on both paths.
	var fullBuilder strings.Builder
	for fullBuilder.Len() <= 1<<20 {
		fullBuilder.WriteString(seedLine + "\n")
	}
	if err := os.WriteFile(filepath.Join(edge, "ledger-full.jsonl"), []byte(fullBuilder.String()), 0o644); err != nil {
		return err
	}
	fullNodeArgs := []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-valid.json",
		"--envelope", "fixtures/envelope-valid.json", "--ledger", "fixtures/edge/ledger-full.jsonl"}
	for _, mode := range []struct {
		name string
		args []string
	}{
		{"node-edge-ledger-full-human", fullNodeArgs},
		{"node-edge-ledger-full-json", append(append([]string{}, fullNodeArgs...), "--json")},
		{"ledger-edge-verify-full-human", []string{"ledger", "verify", "--ledger", "fixtures/edge/ledger-full.jsonl"}},
		{"ledger-edge-verify-full-json", []string{"ledger", "verify", "--ledger", "fixtures/edge/ledger-full.jsonl", "--json"}},
	} {
		command := exec.Command(bin, mode.args...)
		command.Dir = dir
		var out bytes.Buffer
		command.Stdout = &out
		command.Stderr = &out
		exitCode := 0
		if err := command.Run(); err != nil {
			exitErr, ok := err.(*exec.ExitError)
			if !ok {
				return fmt.Errorf("%s: %v", mode.name, err)
			}
			exitCode = exitErr.ExitCode()
		}
		recorded = append(recorded, map[string]any{
			"name":     mode.name,
			"args":     mode.args,
			"exitCode": exitCode,
			"stdout":   normalize(out.String(), dir, repoDir, bin),
		})
	}

	// A ledger that is VALID and just under the cap, so Open accepts it and the
	// append is what overflows. The cap has two sites in the reference - Open
	// rejects an existing oversized ledger and Append refuses a record that would
	// push one past it - and every case above reaches only the first, so a port
	// that skipped the append-time check stayed green.
	if err := buildNearFullLedger(filepath.Join(edge, "ledger-near-full.jsonl"), repoDir); err != nil {
		return err
	}
	nearFullPath := filepath.Join(edge, "ledger-near-full.jsonl")
	// The append cases are meant to fail, but a fixture that is one byte too
	// small would let them succeed and append - which would both record the
	// wrong oracle and rewrite the fixture under the remaining cases. Snapshot
	// the bytes and restore them before every run, and assert on the first run
	// that the append really is refused.
	nearFull, err := os.ReadFile(nearFullPath)
	if err != nil {
		return err
	}
	nearFullArgs := []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-valid.json",
		"--envelope", "fixtures/envelope-valid.json", "--ledger", "fixtures/edge/ledger-near-full.jsonl"}
	probe := exec.Command(bin, nearFullArgs...)
	probe.Dir = dir
	probeOut, probeErr := probe.CombinedOutput()
	if probeErr == nil || !strings.Contains(string(probeOut), "ledger is full") {
		return fmt.Errorf("near-full ledger did not refuse an append: %v: %s", probeErr, probeOut)
	}
	if err := os.WriteFile(nearFullPath, nearFull, 0o644); err != nil {
		return err
	}
	for _, mode := range []struct {
		name string
		args []string
	}{
		{"ledger-edge-verify-near-full-human", []string{"ledger", "verify", "--ledger", "fixtures/edge/ledger-near-full.jsonl"}},
		{"ledger-edge-verify-near-full-json", []string{"ledger", "verify", "--ledger", "fixtures/edge/ledger-near-full.jsonl", "--json"}},
		{"node-edge-ledger-append-full-human", nearFullArgs},
		{"node-edge-ledger-append-full-json", append(append([]string{}, nearFullArgs...), "--json")},
	} {
		if err := os.WriteFile(nearFullPath, nearFull, 0o644); err != nil {
			return err
		}
		command := exec.Command(bin, mode.args...)
		command.Dir = dir
		var out bytes.Buffer
		command.Stdout = &out
		command.Stderr = &out
		exitCode := 0
		if err := command.Run(); err != nil {
			exitErr, ok := err.(*exec.ExitError)
			if !ok {
				return fmt.Errorf("%s: %v", mode.name, err)
			}
			exitCode = exitErr.ExitCode()
		}
		recorded = append(recorded, map[string]any{
			"name":     mode.name,
			"args":     mode.args,
			"exitCode": exitCode,
			"stdout":   normalize(out.String(), dir, repoDir, bin),
		})
	}

	// ledger rotate: audit + tip-named archive. The success case asserts the
	// rename happened (original absent, archive present with identical bytes);
	// the collision case pins the idempotent shape when the tip-named archive
	// already exists. A broken chain is never rotated.
	rotateSeed := filepath.Join(edge, "ledger-rotate.jsonl")
	if err := os.WriteFile(rotateSeed, seed, 0o644); err != nil {
		return err
	}
	tip8 := seedRecord["record_hash"].(string)[:8]
	for _, mode := range []struct {
		name string
		args []string
	}{
		{"ledger-edge-rotate-human", []string{"ledger", "rotate", "--ledger", "fixtures/edge/ledger-rotate.jsonl"}},
		{"ledger-edge-rotate-json", []string{"ledger", "rotate", "--ledger", "fixtures/edge/ledger-rotate.jsonl", "--json"}},
	} {
		command := exec.Command(bin, mode.args...)
		command.Dir = dir
		var out bytes.Buffer
		command.Stdout = &out
		command.Stderr = &out
		exitCode := 0
		if err := command.Run(); err != nil {
			exitErr, ok := err.(*exec.ExitError)
			if !ok {
				return fmt.Errorf("%s: %v", mode.name, err)
			}
			exitCode = exitErr.ExitCode()
		}
		archive, _ := os.ReadFile(filepath.Join(edge, "ledger-rotate.jsonl."+tip8))
		recorded = append(recorded, map[string]any{
			"name":     mode.name,
			"args":     mode.args,
			"exitCode": exitCode,
			"stdout":   normalize(out.String(), dir, repoDir, bin),
			"files": map[string]any{
				"fixtures/edge/ledger-rotate.jsonl":         "",
				"fixtures/edge/ledger-rotate.jsonl." + tip8: normalize(string(archive), dir, repoDir, bin),
			},
		})
		// Restore the fixture for the next mode.
		if err := os.WriteFile(rotateSeed, seed, 0o644); err != nil {
			return err
		}
		_ = os.Remove(filepath.Join(edge, "ledger-rotate.jsonl."+tip8))
	}
	// Collision: the tip-named archive already exists.
	collisionSeed := filepath.Join(edge, "ledger-rotate-collision.jsonl")
	if err := os.WriteFile(collisionSeed, seed, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(collisionSeed+"."+tip8, seed, 0o644); err != nil {
		return err
	}
	for _, mode := range []struct {
		name string
		args []string
	}{
		{"ledger-edge-rotate-collision-json", []string{"ledger", "rotate", "--ledger", "fixtures/edge/ledger-rotate-collision.jsonl", "--json"}},
		{"ledger-edge-rotate-garbage-json", []string{"ledger", "rotate", "--ledger", "fixtures/edge/ledger-garbage.jsonl", "--json"}},
		{"ledger-edge-rotate-missing-json", []string{"ledger", "rotate", "--ledger", "fixtures/edge/ledger-rotate-missing.jsonl", "--json"}},
	} {
		command := exec.Command(bin, mode.args...)
		command.Dir = dir
		var out bytes.Buffer
		command.Stdout = &out
		command.Stderr = &out
		exitCode := 0
		if err := command.Run(); err != nil {
			exitErr, ok := err.(*exec.ExitError)
			if !ok {
				return fmt.Errorf("%s: %v", mode.name, err)
			}
			exitCode = exitErr.ExitCode()
		}
		recorded = append(recorded, map[string]any{
			"name":     mode.name,
			"args":     mode.args,
			"exitCode": exitCode,
			"stdout":   normalize(out.String(), dir, repoDir, bin),
		})
	}
	// An empty ledger has nothing to archive.
	if err := os.WriteFile(filepath.Join(edge, "ledger-rotate-empty.jsonl"), nil, 0o644); err != nil {
		return err
	}
	emptyArgs := []string{"ledger", "rotate", "--ledger", "fixtures/edge/ledger-rotate-empty.jsonl", "--json"}
	command := exec.Command(bin, emptyArgs...)
	command.Dir = dir
	var emptyOut bytes.Buffer
	command.Stdout = &emptyOut
	command.Stderr = &emptyOut
	emptyCode := 0
	if err := command.Run(); err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			return fmt.Errorf("ledger-edge-rotate-empty-json: %v", err)
		}
		emptyCode = exitErr.ExitCode()
	}
	recorded = append(recorded, map[string]any{
		"name":     "ledger-edge-rotate-empty-json",
		"args":     emptyArgs,
		"exitCode": emptyCode,
		"stdout":   normalize(emptyOut.String(), dir, repoDir, bin),
	})

	// The ledger has three readers with two different path hardenings: the
	// append path (Open) and rotate both reject a symlinked ancestor, while the
	// read-only verify path does not, so the same ledger is accepted by
	// `ledger verify` and refused by `node verify` and `ledger rotate`. A port
	// that shares one resolver gets this wrong in one direction or the other.
	//
	// rotate is recorded last on purpose: it is the only case here that would
	// rename the fixture if the reference ever stopped rejecting the symlink.
	linkDir := filepath.Join(edge, "ledger-link")
	if err := os.RemoveAll(linkDir); err != nil {
		return err
	}
	if err := os.MkdirAll(linkDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(linkDir, "out.jsonl"), seed, 0o644); err != nil {
		return err
	}
	linkPath := filepath.Join(edge, "ledger-linked")
	if err := os.Remove(linkPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Symlink("ledger-link", linkPath); err != nil {
		return err
	}
	for _, mode := range []struct {
		name string
		args []string
	}{
		{"ledger-edge-verify-symlink-ancestor-human", []string{"ledger", "verify", "--ledger", "fixtures/edge/ledger-linked/out.jsonl"}},
		{"ledger-edge-verify-symlink-ancestor-json", []string{"ledger", "verify", "--ledger", "fixtures/edge/ledger-linked/out.jsonl", "--json"}},
		{"node-edge-ledger-symlink-ancestor-human", []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-valid.json",
			"--envelope", "fixtures/envelope-valid.json", "--ledger", "fixtures/edge/ledger-linked/out.jsonl"}},
		{"node-edge-ledger-symlink-ancestor-json", []string{"node", "verify", "--repo", "fixtures/repo", "--packet", "fixtures/packet-valid.json",
			"--envelope", "fixtures/envelope-valid.json", "--ledger", "fixtures/edge/ledger-linked/out.jsonl", "--json"}},
		{"ledger-edge-rotate-symlink-ancestor-human", []string{"ledger", "rotate", "--ledger", "fixtures/edge/ledger-linked/out.jsonl"}},
		{"ledger-edge-rotate-symlink-ancestor-json", []string{"ledger", "rotate", "--ledger", "fixtures/edge/ledger-linked/out.jsonl", "--json"}},
	} {
		command := exec.Command(bin, mode.args...)
		command.Dir = dir
		var out bytes.Buffer
		command.Stdout = &out
		command.Stderr = &out
		exitCode := 0
		if err := command.Run(); err != nil {
			exitErr, ok := err.(*exec.ExitError)
			if !ok {
				return fmt.Errorf("%s: %v", mode.name, err)
			}
			exitCode = exitErr.ExitCode()
		}
		recorded = append(recorded, map[string]any{
			"name":     mode.name,
			"args":     mode.args,
			"exitCode": exitCode,
			"stdout":   normalize(out.String(), dir, repoDir, bin),
		})
	}

	for _, mode := range []struct {
		name  string
		extra []string
	}{
		{"node-edge-ledger-append-human", nil},
		{"node-edge-ledger-append-json", []string{"--json"}},
	} {
		args := append(append([]string{}, seedArgs...), mode.extra...)
		command := exec.Command(bin, args...)
		command.Dir = dir
		var out bytes.Buffer
		command.Stdout = &out
		command.Stderr = &out
		exitCode := 0
		if err := command.Run(); err != nil {
			exitErr, ok := err.(*exec.ExitError)
			if !ok {
				return fmt.Errorf("%s: %v", mode.name, err)
			}
			exitCode = exitErr.ExitCode()
		}
		content, err := os.ReadFile(seedPath)
		if err != nil {
			return err
		}
		recorded = append(recorded, map[string]any{
			"name":     mode.name,
			"args":     args,
			"exitCode": exitCode,
			"stdout":   normalize(out.String(), dir, repoDir, bin),
			"files": map[string]any{
				"fixtures/edge/ledger-seed.jsonl": normalize(string(content), dir, repoDir, bin),
			},
		})
		if err := os.WriteFile(seedPath, seed, 0o644); err != nil {
			return err
		}
	}

	return writeJSON(filepath.Join(dir, "corpus-edge.json"), map[string]any{
		"version": 1,
		"note":    "Edge cases recorded from the Go reference. Same placeholders as corpus.json.",
		"cases":   recorded,
	})
}

func normalize(text, dir, repoDir, bin string) string {
	text = strings.ReplaceAll(text, repoDir, "{{REPO}}")
	text = strings.ReplaceAll(text, dir, "{{DIR}}")
	text = strings.ReplaceAll(text, bin, "{{BIN}}")
	return text
}

// buildNearFullLedger writes a valid, fully chained ledger whose remaining space
// is smaller than the record node verify appends, so an open still succeeds and
// the append is what overflows. Records go through the reference's own ledger
// package, in shrinking steps, so the fill converges in a few dozen writes
// rather than thousands. A failed append marks a store unusable, so each attempt
// reopens.
func buildNearFullLedger(path, repoRoot string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	// Any well-formed SHA-256 will do: this ledger never reaches verification.
	envelope := strings.Repeat("ab", 32)
	binding := strings.Repeat("cd", 32)
	appendReason := func(length int) error {
		store, err := ledger.Open(path, repoRoot)
		if err != nil {
			return err
		}
		defer store.Close()
		_, err = store.Append(envelope, binding, "0.1.0", []ledger.NodeResult{{
			NodeID: "fill",
			Status: "evidence_current",
			Reason: strings.Repeat("x", length),
		}})
		return err
	}
	// The last step is smaller than the record node verify appends, so when the
	// fill stops the space left cannot hold it.
	for _, step := range []int{60000, 6000, 600, 300, 0} {
		for {
			err := appendReason(step)
			if err == nil {
				continue
			}
			var full *ledger.FullError
			if errors.As(err, &full) {
				break
			}
			return err
		}
	}
	return nil
}
