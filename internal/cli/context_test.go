package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"ownscout/internal/evidence"
	"ownscout/internal/nodepacket"
)

func contextRepo(t *testing.T) string {
	t.Helper()
	for _, tool := range []string{"bfd", "bgrep"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is optional; make blood-check requires it", tool)
		}
	}
	root := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"-c", "core.hooksPath=/dev/null", "-c", "user.name=Test", "-c", "user.email=test@example.org",
			"commit", "-q", "--no-gpg-sign", "--allow-empty", "-m", "initial"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git: %v: %s", err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.org/cli\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "limit.go"), []byte("package cli\n\nfunc CreditLimit() int {\n\treturn 99\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestContextCLI(t *testing.T) {
	repo := contextRepo(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	code, output := runTest(t, "context", "--repo", repo, "--query", "credit limit", "--json", "--with-packet")
	if code != 0 {
		t.Fatalf("context: code=%d output=%q", code, output)
	}
	var response struct {
		Results []struct {
			Path string `json:"path"`
			Ref  string `json:"ref"`
		} `json:"results"`
		Packet json.RawMessage `json:"packet"`
	}
	if err := json.Unmarshal([]byte(output), &response); err != nil || len(response.Results) != 1 || response.Results[0].Path != "limit.go" || response.Results[0].Ref == "" {
		t.Fatalf("context response: %s %v", output, err)
	}
	packet, violations := nodepacket.DecodeValid(response.Packet)
	if len(violations) != 0 || len(packet.Evidence) != 1 {
		t.Fatalf("context packet: %s %v", response.Packet, violations)
	}
	report, err := evidence.VerifyPacket(repo, packet)
	if err != nil || !report.Ok {
		t.Fatalf("context packet did not verify: %+v %v", report, err)
	}
	code, output = runTest(t, "context", "expand", "--repo", repo, "--ref", response.Results[0].Ref)
	if code != 0 || !strings.Contains(output, "return 99\n}") {
		t.Fatalf("expand: code=%d output=%q", code, output)
	}
	code, output = runTest(t, "context", "--repo", repo, "--query", "credit", "--with-packet")
	if code != 2 || !strings.Contains(output, "--with-packet requires --json") {
		t.Fatalf("with-packet without json: code=%d output=%q", code, output)
	}
	code, output = runTest(t, "context", "--repo", repo, "--query", "missingtoken", "--json")
	if code != 1 || !strings.Contains(output, "no verified context found") {
		t.Fatalf("no context: code=%d output=%q", code, output)
	}
	code, output = runTest(t, "context", "expand", "--repo", repo, "--ref", "missing", "--json")
	if code != 2 || !strings.Contains(output, "context reference is invalid") {
		t.Fatalf("invalid ref: code=%d output=%q", code, output)
	}
	code, output = runTest(t, "context", "expand", "--help")
	if code != 0 || !strings.Contains(output, "Usage: ownscout context expand") {
		t.Fatalf("expand help: code=%d output=%q", code, output)
	}
}

func TestCollectCLI(t *testing.T) {
	repo := contextRepo(t)
	code, output := runTest(t, "collect", "--repo", repo, "--ext", "go", "--query", "CreditLimit")
	if code != 0 {
		t.Fatalf("collect: code=%d output=%q", code, output)
	}
	packet, violations := nodepacket.DecodeValid([]byte(output))
	if len(violations) != 0 || len(packet.Evidence) != 1 || packet.Evidence[0].Path != "limit.go" || packet.Provenance.Collector != "ownscout" {
		t.Fatalf("collect packet: %s %v", output, violations)
	}
	code, output = runTest(t, "collect", "--repo", repo, "--query", "absent")
	if code != 1 || !strings.Contains(output, "no matching lines") {
		t.Fatalf("collect no match: code=%d output=%q", code, output)
	}
	code, output = runTest(t, "collect", "--help")
	if code != 0 || !strings.Contains(output, "Usage: ownscout collect") {
		t.Fatalf("collect help: code=%d output=%q", code, output)
	}
}
