package contextengine

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Only syntax and term frequencies are cached. Cross-file links and rankings
// depend on the current worktree and are resolved anew on each query.
type declaration struct {
	Name        string
	First, Last int
	Function    bool
	Calls       []string
	Terms       map[string]int
}

type indexedFile struct {
	Hash    string
	Package string
	Decls   []declaration
}

type document struct {
	*declaration
	file, pkg, hash string
	score           float64
	matches         []string
	via             string
}

func parseGo(src []byte) (indexedFile, error) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return indexedFile{}, err
	}
	index := indexedFile{Package: f.Name.Name}
	imports := map[string]string{}
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		alias := path.Base(p)
		if imp.Name != nil {
			alias = imp.Name.Name
		}
		imports[alias] = p
	}
	lines := bytes.Split(src, []byte("\n"))
	newDecl := func(name string, function bool, start, end token.Pos, node ast.Node) declaration {
		// Ignore //line directives: citations address physical file lines.
		first := fs.PositionFor(start, false).Line
		last := fs.PositionFor(end, false).Line
		d := declaration{
			Name:     name,
			First:    first,
			Last:     last,
			Function: function,
			Terms:    frequencies(string(bytes.Join(lines[first-1:last], []byte("\n")))),
		}
		seen := map[string]bool{}
		ast.Inspect(node, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			var callee string
			switch fn := call.Fun.(type) {
			case *ast.Ident:
				callee = fn.Name
			case *ast.SelectorExpr:
				if id, ok := fn.X.(*ast.Ident); ok && imports[id.Name] != "" {
					callee = imports[id.Name] + "." + fn.Sel.Name
				}
			}
			if callee != "" && !seen[callee] {
				d.Calls = append(d.Calls, callee)
				seen[callee] = true
			}
			return true
		})
		return d
	}
	for _, item := range f.Decls {
		switch decl := item.(type) {
		case *ast.FuncDecl:
			start := item.Pos()
			if decl.Doc != nil {
				start = decl.Doc.Pos()
			}
			index.Decls = append(index.Decls, newDecl(decl.Name.Name, decl.Recv == nil && decl.Name.Name != "init", start, item.End(), item))
		case *ast.GenDecl:
			if decl.Tok == token.IMPORT || len(decl.Specs) == 0 {
				continue
			}
			if len(decl.Specs) == 1 {
				start := item.Pos()
				if decl.Doc != nil {
					start = decl.Doc.Pos()
				}
				switch spec := decl.Specs[0].(type) {
				case *ast.TypeSpec:
					index.Decls = append(index.Decls, newDecl(spec.Name.Name, false, start, item.End(), item))
				case *ast.ValueSpec:
					for _, id := range spec.Names {
						index.Decls = append(index.Decls, newDecl(id.Name, false, start, item.End(), item))
					}
				}
				continue
			}
			for _, s := range decl.Specs {
				switch spec := s.(type) {
				case *ast.TypeSpec:
					start := spec.Pos()
					if spec.Doc != nil {
						start = spec.Doc.Pos()
					}
					index.Decls = append(index.Decls, newDecl(spec.Name.Name, false, start, spec.End(), spec))
				case *ast.ValueSpec:
					start := spec.Pos()
					if spec.Doc != nil {
						start = spec.Doc.Pos()
					}
					for _, id := range spec.Names {
						index.Decls = append(index.Decls, newDecl(id.Name, false, start, spec.End(), spec))
					}
				}
			}
		default:
			continue
		}
	}
	return index, nil
}

func readSource(root *os.Root, name string) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%q is not a regular file", name)
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > 1<<20 || !utf8.Valid(data) {
		return nil, fmt.Errorf("%q exceeds 1 MiB or is not UTF-8", name)
	}
	return data, nil
}

func cachePath(repo string, tests bool) (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	// Check the intended location before creating anything in a checkout.
	if rel, err := filepath.Rel(repo, base); err != nil || filepath.IsLocal(rel) {
		return "", fmt.Errorf("cache must be outside the checkout; omit --cache")
	}
	dir := filepath.Join(base, "ownscout", "go-v1")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	if rel, err := filepath.Rel(repo, resolved); err != nil || filepath.IsLocal(rel) {
		return "", fmt.Errorf("cache must be outside the checkout; omit --cache")
	}
	key := fmt.Sprintf("%s\x00tests=%t", repo, tests)
	return filepath.Join(resolved, fmt.Sprintf("%x.json", sha256.Sum256([]byte(key)))), nil
}

func saveIndex(name string, files map[string]indexedFile) error {
	tmp, err := os.CreateTemp(filepath.Dir(name), "index-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(files)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), name)
}

type inventory struct {
	Files   int      `json:"files"`
	Reused  int      `json:"reused"`
	Skipped []string `json:"skipped,omitempty"`
}

func buildIndex(root *os.Root, cache, tests bool, only string) ([]*document, inventory, error) {
	var stats inventory
	paths, err := discover(root.Name(), "go")
	if err != nil {
		return nil, stats, err
	}
	var prev map[string]indexedFile
	var name string
	if cache {
		name, err = cachePath(root.Name(), tests)
		if err != nil {
			return nil, stats, err
		}
		if data, err := os.ReadFile(name); err == nil && json.Unmarshal(data, &prev) != nil {
			prev = nil
		}
	}
	var module string
	if data, err := readSource(root, "go.mod"); err == nil {
		for line := range strings.Lines(string(data)) {
			if fields := strings.Fields(line); len(fields) >= 2 && fields[0] == "module" {
				module = strings.Trim(fields[1], `"`)
				break
			}
		}
	}
	var docs []*document
	files := make(map[string]indexedFile)
	for _, raw := range paths {
		file := filepath.Clean(raw)
		if only != "" && file != only || !tests && strings.HasSuffix(file, "_test.go") {
			continue
		}
		src, err := readSource(root, file)
		if err != nil {
			return nil, stats, err
		}
		hash := fmt.Sprintf("%x", sha256.Sum256(src))
		index := prev[file]
		if index.Hash == hash {
			stats.Reused++
		} else {
			index, err = parseGo(src)
			if err != nil {
				stats.Skipped = append(stats.Skipped, file)
				continue
			}
			index.Hash = hash
		}
		files[file] = index
		stats.Files++
		pkg := path.Join(module, filepath.ToSlash(filepath.Dir(file)))
		if strings.HasSuffix(index.Package, "_test") {
			pkg += "_test"
		}
		for i := range index.Decls {
			docs = append(docs, &document{declaration: &index.Decls[i], file: file, pkg: pkg, hash: hash})
		}
	}
	if cache && (len(prev) != len(files) || stats.Reused != len(files)) {
		if err := saveIndex(name, files); err != nil {
			return nil, stats, err
		}
	}
	return docs, stats, nil
}
