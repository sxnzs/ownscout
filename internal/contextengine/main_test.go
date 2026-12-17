package contextengine

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"ownscout/internal/contract"
	"ownscout/internal/evidence"
	"ownscout/internal/node"
	"ownscout/internal/nodepacket"
)

func TestObservedBytesMustSurviveRecheck(t *testing.T) {
	root := t.TempDir()
	p := contract.Packet{Budget: contract.Budget{MaxEvidence: 1, MaxBytes: 32}}
	if err := addMatch(&p, "needle", "src", 1, "needle\r\n"); err != nil {
		t.Fatal(err)
	}
	for _, contents := range []string{"needle\n", "needle", "needle edited\n"} {
		write(t, root, "src", contents)
		report, err := evidence.VerifyPacket(root, p)
		if err != nil || report.Ok == strings.Contains(contents, "edited") {
			t.Fatalf("recheck %q: %+v, %v", contents, report, err)
		}
	}
}

func write(t *testing.T, root, name, contents string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
}

func bloodRepo(t *testing.T) string {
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
	return root
}

func TestBloodEndToEnd(t *testing.T) {
	root := bloodRepo(t)
	const query = "-[a].*"
	const name = "a :space\nfile.txt"
	write(t, root, name, "first\r\nprivate "+query+"\r\n")
	write(t, root, "z.txt", query)
	write(t, root, "ignored.txt", query)
	write(t, root, ".gitignore", "ignored.txt\n")
	write(t, root, ".hidden.txt", query)
	write(t, root, "wrong.go", query)
	write(t, root, "large.txt", query+"\n"+strings.Repeat("x", 1<<20))
	if err := os.Symlink("z.txt", filepath.Join(root, "alias.txt")); err != nil {
		t.Fatal(err)
	}

	opts := CollectOptions{Repo: root, Query: query, Ext: "txt", Limit: 2}
	data, err := Collect(opts)
	if err != nil {
		t.Fatal(err)
	}
	p, problems := nodepacket.DecodeValid(data)
	if len(problems) != 0 || len(p.Evidence) != 2 || p.Evidence[0].Path != name ||
		p.Evidence[0].LineStart != 2 || p.Evidence[1].Path != "z.txt" {
		t.Fatalf("unexpected citations: %+v, %v", p.Evidence, problems)
	}
	if bytes.Contains(data, []byte("private")) || bytes.Contains(data, []byte(query)) {
		t.Fatal("source text or query leaked into packet")
	}
	if binding, err := node.CanonicalPacketBinding(p); err != nil || binding != p.PacketHash {
		t.Fatalf("packet binding: %q, %v", binding, err)
	}
	write(t, root, "z.txt", "added line\n"+query)
	report, err := evidence.VerifyPacketWithOptions(root, p, evidence.Options{Relocate: true})
	if err != nil || report.Ok || !strings.Contains(report.Results[1].Message, "relocates") {
		t.Fatalf("stale packet: %+v, %v", report, err)
	}
	opts.Limit = 1
	if out, err := Collect(opts); err == nil || !strings.Contains(err.Error(), "--limit") || out != nil {
		t.Fatalf("expected budget failure without a packet, got %s, %v", out, err)
	}
	opts.Query = "absent"
	if out, err := Collect(opts); !errors.Is(err, ErrNoMatch) || out != nil {
		t.Fatalf("expected no match without a packet, got %s, %v", out, err)
	}
}
