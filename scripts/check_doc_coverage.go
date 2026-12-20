//go:build ignore

// Command check_doc_coverage audits Go doc comments across all packages in the
// repository (including platform-specific build-tagged files).
//
// Usage:
//
//	go run scripts/check_doc_coverage.go
//
// It verifies:
//  1. Every non-test package has a package doc comment.
//  2. 100% of exported symbols (types, functions, methods on exported types,
//     constants, and variables) are documented.
//  3. Single-symbol doc comments start with the exact symbol name.
//  4. Intra-repo Go 1.19+ doc links ([Symbol], [Type.Member], [pkg.Symbol],
//     [pkg.Type.Member]) resolve to existing exported declarations.
package main

import (
	"fmt"
	"go/ast"
	"go/doc/comment"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type pkgInfo struct {
	relDir  string
	pkgName string
	hasDoc  bool
	files   []*ast.File
	fset    *token.FileSet
	top     map[string]bool
	members map[string]map[string]bool
}

func main() {
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "getwd: %v\n", err)
		os.Exit(1)
	}

	pkgDirs, err := discoverPackageDirs(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "discover packages: %v\n", err)
		os.Exit(1)
	}

	pkgsByRel := make(map[string]*pkgInfo, len(pkgDirs))
	pkgsByName := make(map[string][]*pkgInfo, len(pkgDirs))
	for _, rel := range pkgDirs {
		info, err := parsePackageDir(root, rel)
		if err != nil {
			fmt.Fprintf(os.Stderr, "parse %s: %v\n", rel, err)
			os.Exit(1)
		}
		if len(info.files) == 0 {
			continue
		}
		pkgsByRel[rel] = info
		pkgsByName[info.pkgName] = append(pkgsByName[info.pkgName], info)
	}

	var rels []string
	for rel := range pkgsByRel {
		rels = append(rels, rel)
	}
	sort.Strings(rels)

	totalSyms, docSyms := 0, 0
	var missingPkgDoc, missingDocs, badPrefixes, brokenLinks []string

	for _, rel := range rels {
		info := pkgsByRel[rel]
		if !info.hasDoc {
			missingPkgDoc = append(missingPkgDoc, rel)
		}
		pkgTotal, pkgDoc := auditPackage(info, pkgsByName, &missingDocs, &badPrefixes, &brokenLinks)
		totalSyms += pkgTotal
		docSyms += pkgDoc
		fmt.Printf("%-28s %4d / %4d\n", rel, pkgDoc, pkgTotal)
	}

	fmt.Printf("\nTotal: %d / %d exported symbols documented (packages=%d, missingPkgDoc=%d, missing=%d, prefixBad=%d, brokenLinks=%d)\n",
		docSyms, totalSyms, len(rels), len(missingPkgDoc), len(missingDocs), len(badPrefixes), len(brokenLinks))

	for _, p := range missingPkgDoc {
		fmt.Println("MISSING_PKG_DOC:", p)
	}
	for _, s := range missingDocs {
		fmt.Println("MISSING:", s)
	}
	for _, s := range badPrefixes {
		fmt.Println("PREFIX:", s)
	}
	for _, s := range brokenLinks {
		fmt.Println("BROKEN_LINK:", s)
	}

	if len(missingPkgDoc) > 0 || len(missingDocs) > 0 || len(badPrefixes) > 0 || len(brokenLinks) > 0 {
		os.Exit(1)
	}
}

func discoverPackageDirs(root string) ([]string, error) {
	seen := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == ".github" || name == "scripts" || name == "vulkan" || name == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		seen[filepath.ToSlash(rel)] = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	dirs := make([]string, 0, len(seen))
	for d := range seen {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	return dirs, nil
}

func parsePackageDir(root, rel string) (*pkgInfo, error) {
	dir := filepath.Join(root, filepath.FromSlash(rel))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	info := &pkgInfo{
		relDir:  rel,
		fset:    token.NewFileSet(),
		top:     map[string]bool{},
		members: map[string]map[string]bool{},
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(info.fset, filepath.Join(dir, e.Name()), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		if info.pkgName == "" {
			info.pkgName = f.Name.Name
		}
		if f.Doc != nil && strings.TrimSpace(f.Doc.Text()) != "" {
			info.hasDoc = true
		}
		info.files = append(info.files, f)
		for _, d := range f.Decls {
			switch decl := d.(type) {
			case *ast.FuncDecl:
				if !decl.Name.IsExported() {
					continue
				}
				if decl.Recv == nil {
					info.top[decl.Name.Name] = true
				} else {
					recv := recvTypeName(decl.Recv.List[0].Type)
					if ast.IsExported(recv) {
						if info.members[recv] == nil {
							info.members[recv] = map[string]bool{}
						}
						info.members[recv][decl.Name.Name] = true
					}
				}
			case *ast.GenDecl:
				for _, s := range decl.Specs {
					switch spec := s.(type) {
					case *ast.TypeSpec:
						if !spec.Name.IsExported() {
							continue
						}
						info.top[spec.Name.Name] = true
						if info.members[spec.Name.Name] == nil {
							info.members[spec.Name.Name] = map[string]bool{}
						}
						if st, ok := spec.Type.(*ast.StructType); ok && st.Fields != nil {
							for _, fld := range st.Fields.List {
								for _, n := range fld.Names {
									if n.IsExported() {
										info.members[spec.Name.Name][n.Name] = true
									}
								}
							}
						}
						if it, ok := spec.Type.(*ast.InterfaceType); ok && it.Methods != nil {
							for _, m := range it.Methods.List {
								for _, n := range m.Names {
									if n.IsExported() {
										info.members[spec.Name.Name][n.Name] = true
									}
								}
							}
						}
					case *ast.ValueSpec:
						for _, n := range spec.Names {
							if n.IsExported() {
								info.top[n.Name] = true
							}
						}
					}
				}
			}
		}
	}
	return info, nil
}

func auditPackage(info *pkgInfo, pkgsByName map[string][]*pkgInfo, missingDocs, badPrefixes, brokenLinks *[]string) (total, documented int) {
	checkDoc := func(pos token.Pos, label, symName string, doc, groupDoc *ast.CommentGroup, requireExactPrefix bool) {
		total++
		cg := doc
		if cg == nil {
			cg = groupDoc
		}
		if cg == nil || strings.TrimSpace(cg.Text()) == "" {
			*missingDocs = append(*missingDocs, fmt.Sprintf("%s: %s", info.fset.Position(pos), label))
			return
		}
		documented++
		text := strings.TrimSpace(cg.Text())
		if requireExactPrefix && doc != nil {
			fields := strings.Fields(text)
			if len(fields) > 0 {
				firstWord := strings.TrimRight(fields[0], ".,:;()")
				if firstWord != symName &&
					!strings.HasPrefix(text, symName+" ") &&
					!strings.HasPrefix(text, symName+".") &&
					!strings.HasPrefix(text, symName+",") {
					*badPrefixes = append(*badPrefixes, fmt.Sprintf("%s: %s -> starts with %q", info.fset.Position(pos), label, fields[0]))
				}
			}
		}
		checkDocLinks(info, pos, label, text, pkgsByName, brokenLinks)
	}

	for _, f := range info.files {
		if f.Doc != nil && strings.TrimSpace(f.Doc.Text()) != "" {
			checkDocLinks(info, f.Package, "package "+info.pkgName, strings.TrimSpace(f.Doc.Text()), pkgsByName, brokenLinks)
		}
		for _, d := range f.Decls {
			switch decl := d.(type) {
			case *ast.FuncDecl:
				if !decl.Name.IsExported() {
					continue
				}
				if decl.Recv != nil {
					recv := recvTypeName(decl.Recv.List[0].Type)
					if !ast.IsExported(recv) {
						continue
					}
					checkDoc(decl.Pos(), recv+"."+decl.Name.Name, decl.Name.Name, decl.Doc, nil, true)
				} else {
					checkDoc(decl.Pos(), decl.Name.Name, decl.Name.Name, decl.Doc, nil, true)
				}
			case *ast.GenDecl:
				for _, s := range decl.Specs {
					switch spec := s.(type) {
					case *ast.TypeSpec:
						if !spec.Name.IsExported() {
							continue
						}
						doc := spec.Doc
						if doc == nil && len(decl.Specs) == 1 {
							doc = decl.Doc
						}
						checkDoc(spec.Pos(), "type "+spec.Name.Name, spec.Name.Name, doc, decl.Doc, true)
					case *ast.ValueSpec:
						for _, n := range spec.Names {
							if !n.IsExported() {
								continue
							}
							doc := spec.Doc
							if doc == nil && spec.Comment != nil {
								doc = spec.Comment
							}
							if doc == nil && len(decl.Specs) == 1 {
								doc = decl.Doc
							}
							reqPrefix := len(decl.Specs) == 1 && len(spec.Names) == 1
							checkDoc(n.Pos(), n.Name, n.Name, doc, decl.Doc, reqPrefix)
						}
					}
				}
			}
		}
	}
	return total, documented
}

func checkDocLinks(info *pkgInfo, pos token.Pos, label, text string, pkgsByName map[string][]*pkgInfo, brokenLinks *[]string) {
	var cp comment.Parser
	doc := cp.Parse(text)
	var walk func(comment.Block)
	walkText := func(ts []comment.Text) {
		for _, t := range ts {
			dl, ok := t.(*comment.DocLink)
			if !ok {
				continue
			}
			var targets []*pkgInfo
			if dl.ImportPath == "" {
				targets = []*pkgInfo{info}
			} else {
				parts := strings.Split(dl.ImportPath, "/")
				pkgName := parts[len(parts)-1]
				targets = pkgsByName[pkgName]
				if len(targets) == 0 {
					// External or standard-library package reference.
					continue
				}
			}
			if dl.Name == "" {
				// Package-only link like [core].
				continue
			}
			valid := false
			for _, tgt := range targets {
				if dl.Recv == "" {
					if tgt.top[dl.Name] {
						valid = true
						break
					}
				} else if tgt.members[dl.Recv] != nil && tgt.members[dl.Recv][dl.Name] {
					valid = true
					break
				}
			}
			if !valid {
				*brokenLinks = append(*brokenLinks, fmt.Sprintf("%s: %s -> [%s.%s.%s]", info.fset.Position(pos), label, dl.ImportPath, dl.Recv, dl.Name))
			}
		}
	}
	walk = func(b comment.Block) {
		switch blk := b.(type) {
		case *comment.Paragraph:
			walkText(blk.Text)
		case *comment.Heading:
			walkText(blk.Text)
		case *comment.List:
			for _, it := range blk.Items {
				for _, sb := range it.Content {
					walk(sb)
				}
			}
		}
	}
	for _, b := range doc.Content {
		walk(b)
	}
}

func recvTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return recvTypeName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return recvTypeName(t.X)
	case *ast.IndexListExpr:
		return recvTypeName(t.X)
	}
	return ""
}
