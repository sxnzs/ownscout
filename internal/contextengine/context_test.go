package contextengine

import (
	"bytes"
	"encoding/json"
	"errors"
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
	query := QueryOptions{Repo: repo, Query: "credit limit", Limit: 6, Budget: 4096, Cache: true, JSON: true, Packet: true}
	check := func(reused int) response {
		t.Helper()
		data, err := Run(query)
		var r response
		if err != nil || json.Unmarshal(data, &r) != nil || len(data) > 4096 || len(r.Results) != 2 ||
			r.Index.Files != 2 || r.Index.Reused != reused || len(r.Index.Skipped) != 1 ||
			r.ContextID == "" || r.Lead == "" || len(r.Uncertainty) == 0 || len(r.Next) == 0 ||
			r.Results[0].ID != "E1" || r.Results[0].Freshness != "current" || !strings.HasPrefix(r.Results[0].ContentHash, "sha256:") ||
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
	expanded, err := Run(QueryOptions{Repo: repo, Ref: ref, Limit: 1, Budget: 65536, Tests: true})
	if err != nil || !bytes.Contains(expanded, []byte("return 99\n}")) {
		t.Fatalf("did not expand to complete definition: %s %v", expanded, err)
	}
	if _, err := Run(QueryOptions{Repo: repo, Ref: ref, Limit: 1, Budget: 100, Tests: true}); !errors.Is(err, ErrBudget) {
		t.Fatalf("expand budget: %v", err)
	}
	if _, err := Run(QueryOptions{Repo: repo, Query: "credit", Limit: 6, Budget: 30}); !errors.Is(err, ErrBudget) {
		t.Fatalf("query budget: %v", err)
	}
	// Change only the tail, keeping HEAD and the cited preview unchanged.
	write(t, repo, file, strings.Replace(src, "99", "55", 1))
	if _, err := Run(QueryOptions{Repo: repo, Ref: ref, Limit: 1, Budget: 65536, Tests: true}); !errors.Is(err, ErrStale) {
		t.Fatalf("stale expand: %v", err)
	}
	updated := check(1)
	if updated.Results[0].Ref == ref {
		t.Fatal("dirty edit reused old reference")
	}
	if err := os.Remove(filepath.Join(repo, "scratch.go")); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(QueryOptions{Repo: repo, Query: "nonexistenttoken", Limit: 6, Budget: 4096}); !errors.Is(err, ErrNoContext) {
		t.Fatalf("no context: %v", err)
	}
	if _, err := Run(QueryOptions{Repo: repo, Ref: "missing", Limit: 1, Budget: 65536, Tests: true}); !errors.Is(err, ErrStale) {
		t.Fatalf("missing reference: %v", err)
	}
}
