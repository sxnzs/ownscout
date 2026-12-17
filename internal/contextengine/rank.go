package contextengine

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"math"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Split on punctuation, camelCase and the last capital in an acronym (HTTPServer).
func frequencies(text string) map[string]int {
	counts := make(map[string]int)
	for _, word := range strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}) {
		runes := []rune(word)
		start := 0
		for i := 1; i <= len(runes); i++ {
			if i < len(runes) && !(unicode.IsUpper(runes[i]) &&
				(unicode.IsLower(runes[i-1]) || i+1 < len(runes) && unicode.IsLower(runes[i+1]))) {
				continue
			}
			part := strings.ToLower(string(runes[start:i]))
			start = i
			if len(part) > 4 && !strings.HasSuffix(part, "ss") && !strings.HasSuffix(part, "us") {
				part = strings.TrimSuffix(part, "s")
			}
			switch part {
			case "a", "an", "and", "are", "be", "by", "can", "do", "does", "for", "from", "how",
				"in", "is", "it", "of", "on", "or", "that", "the", "this", "to", "what", "when",
				"where", "which", "why", "with", "would":
				continue
			}
			counts[part]++
		}
	}
	return counts
}

// Blood counts whole matching lines, including package comments and imports
// that belong to no declaration. NUL terminates the path, not the count.
func fileHits(repo, query string, docs []*document) (map[string]int, error) {
	args := []string{"--no-config", "-0", "-c", "-H", "-i", "-F"}
	words := strings.FieldsFunc(strings.ToLower(query), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '_'
	})
	seen := map[string]bool{}
	for _, word := range words {
		if len(word) >= 3 && !seen[word] && len(frequencies(word)) > 0 {
			args = append(args, "-e", word)
			seen[word] = true
		}
	}
	if len(seen) == 0 {
		return nil, nil
	}
	args = append(args, "--")
	var files []string
	for _, d := range docs {
		files = append(files, d.file)
	}
	hits := map[string]int{}
	for batch := range batches(slices.Compact(files)) {
		cmd := exec.Command("bgrep", append(args, batch...)...)
		cmd.Dir = repo
		out, err := cmd.Output()
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("bgrep file ranking: %w", err)
		}
		for len(out) > 0 {
			path, tail, ok := bytes.Cut(out, []byte{0})
			count, rest, newline := bytes.Cut(tail, []byte{'\n'})
			n, err := strconv.Atoi(string(count))
			if !ok || !newline || err != nil || n < 0 {
				return nil, errors.New("invalid bgrep count output")
			}
			hits[filepath.Clean(string(path))] = n
			out = rest
		}
	}
	return hits, nil
}

func rank(docs []*document, query string, hits map[string]int) []*document {
	words := frequencies(query)
	var terms []string
	for term := range words {
		terms = append(terms, term)
	}
	slices.Sort(terms)
	df := map[string]int{}
	length := make(map[*document]int, len(docs))
	total := 0
	for _, d := range docs {
		for term, count := range d.Terms {
			length[d] += count
			if words[term] > 0 {
				df[term]++
			}
		}
		total += length[d]
	}
	if total == 0 {
		return nil
	}
	// BM25 with extra weight for declaration names and exact symbol queries.
	avg := float64(total) / float64(len(docs))
	for _, d := range docs {
		name := frequencies(d.Name)
		for _, term := range terms {
			count := d.Terms[term]
			if count == 0 {
				continue
			}
			idf := math.Log((float64(len(docs)) + 1) / (float64(df[term]) + 0.5))
			tf := float64(count)
			weight := tf * 2.2 / (tf + 1.2*(0.25+0.75*float64(length[d])/avg))
			if name[term] > 0 {
				weight += 1.5
			}
			d.score += idf * weight
			d.matches = append(d.matches, term)
		}
		if strings.EqualFold(d.Name, strings.TrimSpace(query)) {
			d.score += 25
		}
	}
	linkCalls(docs)
	candidates := slices.DeleteFunc(docs, func(d *document) bool { return d.score == 0 })
	slices.SortStableFunc(candidates, func(a, b *document) int { return cmp.Compare(b.score, a.score) })
	if len(candidates) == 0 {
		return nil
	}
	// Keep the strongest declaration first. For the next two slots, use
	// Blood's file-level ranking and take the best declaration in each file.
	first := []*document{candidates[0]}
	seen := map[string]bool{}
	seen[first[0].file] = true
	for len(first) < 3 {
		var best *document
		for _, d := range candidates {
			if !seen[d.file] && (best == nil || hits[d.file] > hits[best.file]) {
				best = d
			}
		}
		if best == nil {
			break
		}
		seen[best.file] = true
		first = append(first, best)
	}
	rest := slices.DeleteFunc(candidates, func(d *document) bool { return slices.Contains(first, d) })
	return append(first, rest...)
}

// Propagate only one hop from lexical scores. Ambiguous definitions (such
// as different build tags) never get an edge. This is syntax, not type checking.
func linkCalls(docs []*document) {
	defs := map[string]*document{}
	for _, d := range docs {
		if d.Function {
			key := d.pkg + "." + d.Name
			if _, exists := defs[key]; exists {
				defs[key] = nil
			} else {
				defs[key] = d
			}
		}
	}
	bonus := map[*document]float64{}
	offer := func(d *document, score float64, why string) {
		if score > bonus[d] {
			bonus[d] = score
			d.via = why
		}
	}
	for _, caller := range docs {
		for _, call := range caller.Calls {
			if !strings.Contains(call, ".") {
				call = caller.pkg + "." + call
			}
			if target := defs[call]; target != nil && target != caller {
				offer(target, caller.score*0.32, "called by "+caller.Name)
				offer(caller, target.score*0.45, "calls "+target.Name)
			}
		}
	}
	for d, score := range bonus {
		d.score += score
	}
}
