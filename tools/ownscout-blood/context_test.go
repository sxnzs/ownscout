package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ownscout/internal/evidence"
	"ownscout/internal/nodepacket"
)

func TestCallLinksRespectPackageAndPhysicalLines(t *testing.T) {
	src := `package main
import store "example.org/lib"
//line virtual.go:800
func Run() { store.CheckQuota() }
`
	index, err := parseGo([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	// The leading directive belongs to the declaration's comment group.
	if d := index.Decls[0]; d.First != 3 || d.Last != 4 {
		t.Fatalf("cited virtual location: %+v", d)
	}
	docs := []*document{
		{declaration: &index.Decls[0], pkg: "example.org", file: "main.go"},
		{declaration: &declaration{Name: "CheckQuota", Function: true}, pkg: "example.org/lib", file: "lib/quota.go"},
		{declaration: &declaration{Name: "CheckQuota", Function: true}, pkg: "other", file: "other/quota.go"},
	}
	ranked := rank(docs, "Run", nil)
	if len(ranked) != 2 || ranked[1].file != "lib/quota.go" || ranked[1].via != "called by Run" {
		t.Fatalf("wrong package or missing call neighbor: %+v", ranked)
	}
}

func TestContextWorkflow(t *testing.T) {
	repo := bloodRepo(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	write(t, repo, "go.mod", "module example.org/demo\n")
	const file = "credit limit.go"
	src := "package demo\r\nfunc CreditLimit() int {\r\n" + strings.Repeat("// padding\r\n", 16) + "return 99\r\n}"
	write(t, repo, file, src)
	write(t, repo, "entry.go", "package demo\nfunc Main() int { return CreditLimit() }\n")
	write(t, repo, "scratch.go", "package")
	write(t, repo, "credit_test.go", "package demo\nfunc TestCreditLimit() {}\n")
	write(t, repo, ".gitignore", "private.go\n")
	write(t, repo, "private.go", "package demo\nfunc CreditLimit() {}\n")
	if err := os.Symlink(file, filepath.Join(repo, "alias.go")); err != nil {
		t.Fatal(err)
	}
	run := func(status int, mode string, args ...string) []byte {
		t.Helper()
		var out, diagnostic bytes.Buffer
		code := contextCommand(mode, append([]string{"--repo", repo}, args...), &out, &diagnostic)
		if code != status || (code != 0 && (out.Len() != 0 || diagnostic.Len() == 0)) {
			t.Fatalf("%s %v: exit %d, out=%q, err=%q", mode, args, code, &out, &diagnostic)
		}
		return out.Bytes()
	}
	query := []string{"--query", "credit limit", "--json", "--cache", "--with-packet", "--budget-bytes", "4096"}
	check := func(reused int) response {
		t.Helper()
		data := run(0, "context", query...)
		var r response
		if err := json.Unmarshal(data, &r); err != nil || len(data) > 4096 || len(r.Results) != 2 ||
			r.Index.Files != 2 || r.Index.Reused != reused || len(r.Index.Skipped) != 1 ||
			r.Results[0].Path != file || r.Results[0].Last >= 20 || r.Packet == nil {
			t.Fatalf("unexpected context: %s, %v", data, err)
		}
		packet, err := json.Marshal(r.Packet)
		if err != nil {
			t.Fatal(err)
		}
		p, violations := nodepacket.DecodeValid(packet)
		if len(violations) != 0 || len(p.Evidence) != 2 {
			t.Fatalf("invalid packet: %s %v", packet, violations)
		}
		report, err := evidence.VerifyPacket(repo, p)
		if err != nil || !report.Ok {
			t.Fatalf("cannot reuse packet: %+v %v", report, err)
		}
		return r
	}
	cold, warm := check(0), check(2)
	ref := cold.Results[0].Ref
	if ref != warm.Results[0].Ref {
		t.Fatal("cache changed the selected reference")
	}
	expanded := run(0, "expand", "--ref", ref)
	if !bytes.Contains(expanded, []byte("return 99\n}")) {
		t.Fatalf("did not expand to complete definition: %s", expanded)
	}
	run(2, "expand", "--ref", ref, "--budget-bytes", "100")
	run(2, "context", "--query", "credit", "--budget-bytes", "30")
	// Change only the tail, keeping HEAD and the cited preview unchanged.
	write(t, repo, file, strings.Replace(src, "99", "55", 1))
	run(1, "expand", "--ref", ref)
	updated := check(1)
	if updated.Results[0].Ref == ref {
		t.Fatal("dirty edit reused old reference")
	}
	if err := os.Remove(filepath.Join(repo, "scratch.go")); err != nil {
		t.Fatal(err)
	}
	run(1, "context", "--query", "nonexistenttoken")
	run(2, "context", "--query", "credit", "--with-packet")
	run(2, "expand", "--ref", "missing")
}
