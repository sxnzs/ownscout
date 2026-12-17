package contextengine

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"ownscout/internal/contract"
)

func discover(root, ext string) ([]string, error) {
	args := []string{"-0", "--no-follow", "--show-errors", "-t", "f", "-S", "-1048577b"}
	if ext != "" {
		args = append(args, "-e", ext)
	}
	find := exec.Command("bfd", append(args, ".")...)
	find.Dir = root
	var warnings bytes.Buffer
	find.Stderr = &warnings
	out, err := find.Output()
	if warnings.Len() != 0 {
		return nil, fmt.Errorf("bfd: %s", strings.TrimSpace(warnings.String()))
	}
	if err != nil {
		return nil, fmt.Errorf("bfd: %w", err)
	}
	if len(out) == 0 {
		return nil, nil
	}
	if out[len(out)-1] != 0 {
		return nil, errors.New("bfd returned an incomplete file list")
	}

	// NUL framing preserves unusual names. Bound argv, not the number of
	// files searched, and keep match order independent of the walker threads.
	paths := strings.Split(string(out[:len(out)-1]), "\x00")
	for _, path := range paths {
		if !filepath.IsLocal(path) || path == "-" {
			return nil, fmt.Errorf("unexpected bfd path %q", path)
		}
	}
	slices.Sort(paths)
	return paths, nil
}

func batches(paths []string) iter.Seq[[]string] {
	return func(yield func([]string) bool) {
		for len(paths) > 0 {
			n, size := 0, 0
			for n < len(paths) && size < 64<<10 && n < 1024 {
				size += len(paths[n]) + 1
				n++
			}
			if !yield(paths[:n]) {
				return
			}
			paths = paths[n:]
		}
	}
}

func search(root string, opts CollectOptions, packet *contract.Packet) error {
	paths, err := discover(root, opts.Ext)
	if err != nil {
		return err
	}
	for batch := range batches(paths) {
		if err := searchBatch(root, opts.Query, batch, packet); err != nil {
			return err
		}
	}
	return nil
}

func searchBatch(root, query string, paths []string, packet *contract.Packet) error {
	args := []string{"--no-config", "--no-encoding", "--json", "--sort", "path", "-F", "-e", query, "--"}
	cmd := exec.Command("bgrep", append(args, paths...)...)
	cmd.Dir = root
	cmd.Stderr = os.Stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("bgrep: %w", err)
	}
	before := len(packet.Evidence)
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(nil, 4<<20)
	summary := false
	for scanner.Scan() {
		var record struct {
			Type string
			Data struct {
				Path, Lines struct{ Text string }
				LineNumber  int `json:"line_number"`
			}
		}
		if err = json.Unmarshal(scanner.Bytes(), &record); err != nil {
			break
		}
		switch record.Type {
		case "match":
			data := record.Data
			err = addMatch(packet, query, data.Path.Text, data.LineNumber, data.Lines.Text)
		case "summary":
			summary = true
		case "begin", "end":
		default:
			err = fmt.Errorf("unknown record %q", record.Type)
		}
		if err != nil {
			break
		}
	}
	if err = errors.Join(err, scanner.Err()); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return fmt.Errorf("bgrep: %w", err)
	}
	err = cmd.Wait()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 && len(packet.Evidence) == before {
		return nil
	}
	if err != nil {
		return fmt.Errorf("bgrep: %w", err)
	}
	if !summary || len(packet.Evidence) == before {
		return errors.New("incomplete bgrep output")
	}
	return nil
}

func addMatch(p *contract.Packet, query, path string, number int, text string) error {
	if p.Budget.UsedEvidence >= p.Budget.MaxEvidence {
		return fmt.Errorf("more than %d matching lines; narrow the query or increase --limit", p.Budget.MaxEvidence)
	}
	// Hash the observed bytes, not a later read that might silently bless a
	// concurrent edit. The verifier independently reads the working tree.
	if strings.HasSuffix(text, "\n") {
		text = strings.TrimSuffix(strings.TrimSuffix(text, "\n"), "\r")
	}
	if !filepath.IsLocal(path) || number < 1 || !utf8.ValidString(text) ||
		strings.Contains(text, "\n") || !strings.Contains(text, query) {
		return errors.New("expected a repository-relative, single-line text match")
	}
	line := text + "\n"
	p.Budget.UsedBytes += int64(len(line))
	if p.Budget.UsedBytes > p.Budget.MaxBytes {
		return errors.New("matching lines exceed 1 MiB; narrow the query")
	}
	p.Budget.UsedEvidence++
	p.Evidence = append(p.Evidence, contract.Evidence{
		EvidenceID:  fmt.Sprintf("hit-%d", p.Budget.UsedEvidence),
		Kind:        "source",
		Source:      "bgrep",
		Commit:      p.HeadCommit,
		Path:        filepath.Clean(path),
		LineStart:   number,
		LineEnd:     number,
		ContentHash: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(line))),
		CollectedAt: p.IssuedAt,
	})
	return nil
}
