package main

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// The layering check keeps three descriptions of the architecture in step: the layers in
// docs/reference/layering.md, the directories that hold Go packages, and the depguard rules in
// .golangci.yml that enforce what each layer may import.
//
// Each layer section of the document carries two machine-read lines:
//
//	**Packages:** `internal/common/math`, `internal/common/datastructures`.
//	**Rule:** `common-is-pure`
//
// and may carry two more, which headless.go and the simulation_determinism linter read (the
// linter reads them when it runs; see dev/linters/layering.go):
//
//	**Headless:** yes
//	**Deterministic:** yes            (or the packages of the layer that are, in backticks)
//
// A layer that nothing restricts says `**Rule:** none`. The check fails when a package is in
// no layer or in two, when a listed package does not exist, when a rule is named by no layer
// or does not exist, when the files a rule applies to are not exactly the packages of its
// layer, and when one entry of a rule's allow or deny list is a prefix of another. The last
// two are the ones that matter most, because lint passes either way: a package that its
// layer's rule does not cover is not held to anything, and a list with overlapping prefixes
// lets through imports it reads as denying (see overlappingPrefixes). It also fails when a
// **Deterministic:** line names a package that is not on its layer's **Packages:** line, and
// when no layer has one.
const (
	layeringDoc  = "docs/reference/layering.md"
	golangciFile = ".golangci.yml"
)

// packageRoots are the directories whose Go packages belong to a layer. Tools under dev are
// separate programs and are left out.
var packageRoots = []string{"assets", "cmd", "internal"}

var (
	layerHeading = regexp.MustCompile("(?m)^### (.+)$")
	packagesLine = regexp.MustCompile(`(?m)^\*\*Packages:\*\*(.*)$`)
	ruleLine     = regexp.MustCompile(`(?m)^\*\*Rule:\*\*(.*)$`)
	headlessLine = regexp.MustCompile(`(?m)^\*\*Headless:\*\*(.*)$`)
	determinLine = regexp.MustCompile(`(?m)^\*\*Deterministic:\*\*(.*)$`)
	codeSpan     = regexp.MustCompile("`([^`]+)`")
)

type layer struct {
	name     string
	packages []string
	rule     string // empty when the layer has none

	// headless says that the layer builds and tests without cgo, and deterministic holds
	// the packages of the layer that the simulation_determinism linter covers. Both come
	// from optional lines.
	headless      bool
	deterministic []string
}

func runLayering(repo *Repo) []Finding {
	if !repo.Exists(layeringDoc) {
		return []Finding{layeringFinding("doc-missing", layeringDoc,
			"the layering document does not exist",
			"restore "+layeringDoc+", which lists the packages of each layer and the depguard rule that enforces it")}
	}

	layers, findings := parseLayers(repo.Read(layeringDoc))
	rules := parseDepguardRules(repo.Read(golangciFile))
	packages := goPackages(repo)

	deterministic := 0
	for _, l := range layers {
		for _, pkg := range l.deterministic {
			deterministic++
			if !slices.Contains(l.packages, pkg) {
				findings = append(findings, layeringFinding("deterministic-package-not-in-layer", layeringDoc,
					fmt.Sprintf("the **Deterministic:** line of layer %q names %s, which is not on its **Packages:** line, so the simulation_determinism linter would cover a package that is not there", l.name, pkg),
					"name only packages of the layer, or write yes for all of them"))
			}
		}
	}
	if deterministic == 0 {
		findings = append(findings, layeringFinding("no-deterministic-packages", layeringDoc,
			"no layer has a **Deterministic:** line, so the simulation_determinism linter, which reads them, reports a finding on every package",
			"restore the **Deterministic:** lines of the layers the simulation is built from"))
	}

	layerOf := map[string]string{}
	for _, l := range layers {
		for _, pkg := range l.packages {
			if other, ok := layerOf[pkg]; ok {
				findings = append(findings, layeringFinding("package-in-two-layers", layeringDoc,
					fmt.Sprintf("%s is listed in both %q and %q", pkg, other, l.name),
					"list the package in the one layer whose rule it should be held to"))
				continue
			}
			layerOf[pkg] = l.name

			if !slices.Contains(packages, pkg) {
				findings = append(findings, layeringFinding("package-missing-from-tree", layeringDoc,
					fmt.Sprintf("%s is listed in %q but holds no Go files", pkg, l.name),
					"remove it from the **Packages:** line, or correct the path"))
			}
		}
	}

	for _, pkg := range packages {
		if _, ok := layerOf[pkg]; !ok {
			findings = append(findings, layeringFinding("package-missing-from-doc", pkg,
				"the package is in no layer of "+layeringDoc+", so no rule says what it may import",
				"add it to the **Packages:** line of the layer it belongs to, and to the files of that layer's rule in "+golangciFile))
		}
	}

	named := map[string]bool{}
	for _, l := range layers {
		if l.rule == "" {
			continue
		}
		named[l.rule] = true

		rule, ok := rules[l.rule]
		if !ok {
			findings = append(findings, layeringFinding("rule-missing", golangciFile,
				fmt.Sprintf("layer %q names the depguard rule %s, which does not exist", l.name, l.rule),
				"add the rule under linters.settings.depguard.rules, or correct the **Rule:** line"))
			continue
		}

		for _, pkg := range packages {
			covered := slices.ContainsFunc(rule.files, func(glob string) bool { return globMatches(glob, pkg+"/file.go") })
			inLayer := slices.Contains(l.packages, pkg)

			switch {
			case inLayer && !covered:
				findings = append(findings, layeringFinding("package-not-covered-by-rule", golangciFile,
					fmt.Sprintf("%s is in layer %q but no files pattern of the rule %s matches it, so its imports are not checked", pkg, l.name, l.rule),
					fmt.Sprintf("add \"**/%s/*.go\" to the files of %s", pkg, l.rule)))
			case !inLayer && covered:
				findings = append(findings, layeringFinding("rule-covers-other-layer", golangciFile,
					fmt.Sprintf("the rule %s of layer %q applies to %s, which is in layer %q", l.rule, l.name, pkg, layerOf[pkg]),
					"narrow the files of the rule, or move the package to the layer in "+layeringDoc))
			}
		}
	}

	for _, rule := range sortedKeys(rules) {
		for _, list := range []struct {
			name    string
			entries []string
		}{{"allow", rules[rule].allow}, {"deny", rules[rule].deny}} {
			for _, pair := range overlappingPrefixes(list.entries) {
				findings = append(findings, layeringFinding("rule-prefixes-overlap", golangciFile,
					fmt.Sprintf("the %s list of the depguard rule %s holds %s, which is a prefix of %s; depguard tests an import against only the nearest entry before it, so imports that sort after the longer one are not matched by the shorter", list.name, rule, pair[0], pair[1]),
					fmt.Sprintf("list packages so that no entry is a prefix of another: end %s with $ if it means that one package, or remove the longer entry", pair[0])))
			}
		}

		if !named[rule] {
			findings = append(findings, layeringFinding("rule-missing-from-doc", golangciFile,
				fmt.Sprintf("the depguard rule %s is named by no layer of %s", rule, layeringDoc),
				"name it on the **Rule:** line of the layer it enforces, or remove it"))
		}
	}

	return findings
}

func layeringFinding(code, path, problem, fix string) Finding {
	return Finding{Check: "layering", Code: code, Path: path, Problem: problem, Fix: fix}
}

// parseLayers reads the layer sections: each third-level heading that is followed, before
// the next heading, by a **Packages:** line.
func parseLayers(doc string) (layers []layer, findings []Finding) {
	headings := layerHeading.FindAllStringSubmatchIndex(doc, -1)
	for i, heading := range headings {
		end := len(doc)
		if i+1 < len(headings) {
			end = headings[i+1][0]
		}
		if next := strings.Index(doc[heading[1]:end], "\n## "); next >= 0 {
			end = heading[1] + next
		}

		name := strings.Trim(doc[heading[2]:heading[3]], "` ")
		section := doc[heading[1]:end]

		packages := packagesLine.FindStringSubmatch(section)
		if packages == nil {
			continue
		}

		l := layer{name: name}
		for _, span := range codeSpan.FindAllStringSubmatch(packages[1], -1) {
			l.packages = append(l.packages, strings.TrimSuffix(span[1], "/"))
		}

		rule := ruleLine.FindStringSubmatch(section)
		switch {
		case rule == nil:
			findings = append(findings, layeringFinding("layer-without-rule-line", layeringDoc,
				fmt.Sprintf("layer %q has no **Rule:** line", name),
				"add `**Rule:**` followed by the depguard rule in backticks, or by the word none and why nothing restricts the layer"))
		case strings.HasPrefix(strings.TrimSpace(rule[1]), "none"):
			// Nothing restricts the layer, and the rest of the line says why.
		case codeSpan.MatchString(rule[1]):
			l.rule = codeSpan.FindStringSubmatch(rule[1])[1]
		default:
			findings = append(findings, layeringFinding("layer-without-rule-line", layeringDoc,
				fmt.Sprintf("the **Rule:** line of layer %q names no rule", name),
				"put the depguard rule in backticks, or write none and why nothing restricts the layer"))
		}

		if line := headlessLine.FindStringSubmatch(section); line != nil {
			l.headless = strings.HasPrefix(strings.TrimSpace(line[1]), "yes")
		}

		if line := determinLine.FindStringSubmatch(section); line != nil {
			if strings.HasPrefix(strings.TrimSpace(line[1]), "yes") {
				l.deterministic = l.packages
			} else {
				for _, span := range codeSpan.FindAllStringSubmatch(line[1], -1) {
					l.deterministic = append(l.deterministic, strings.TrimSuffix(span[1], "/"))
				}
			}
		}

		layers = append(layers, l)
	}

	return layers, findings
}

// goPackages returns the directories beneath the package roots that hold Go files.
func goPackages(repo *Repo) []string {
	var packages []string
	for _, root := range packageRoots {
		for _, file := range repo.Files(root, ".go") {
			if dir := path.Dir(file); !slices.Contains(packages, dir) && !strings.Contains(file, "/testdata/") {
				packages = append(packages, dir)
			}
		}
	}

	slices.Sort(packages)
	return packages
}

var (
	depguardRuleKey = regexp.MustCompile(`^        ([A-Za-z0-9_-]+):\s*$`)
	listItem        = regexp.MustCompile(`^\s+- (?:pkg:\s*)?"?([^"]+?)"?\s*$`)
)

// depguardRule is what the check reads of one rule: the files it applies to and the package
// prefixes it allows and denies.
type depguardRule struct {
	files []string
	allow []string
	deny  []string
}

// parseDepguardRules reads the name, files patterns, and package lists of each depguard rule.
// It reads the configuration by its indentation and not as YAML, which holds as long as the
// file keeps the shape golangci-lint documents: linters.settings.depguard.rules.<name>, with
// files, allow, and deny beneath it. A deny entry is `- pkg: <prefix>` followed by its desc.
func parseDepguardRules(config string) map[string]*depguardRule {
	rules := map[string]*depguardRule{}

	var inRules bool
	var current *depguardRule
	var list *[]string
	for line := range strings.SplitSeq(config, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))

		switch {
		case !inRules:
			inRules = line == "    depguard:"
		case indent <= 4:
			return rules
		case depguardRuleKey.MatchString(line):
			current = &depguardRule{}
			rules[depguardRuleKey.FindStringSubmatch(line)[1]] = current
			list = nil
		case indent == 10 && current != nil:
			switch trimmed {
			case "files:":
				list = &current.files
			case "allow:":
				list = &current.allow
			case "deny:":
				list = &current.deny
			default:
				list = nil
			}
		case list != nil:
			if item := listItem.FindStringSubmatch(line); item != nil {
				*list = append(*list, item[1])
			}
		}
	}

	return rules
}

// overlappingPrefixes returns each pair of entries of one depguard package list where the
// first is a prefix of the second.
//
// depguard keeps a list sorted and tests an import against one entry only: the last that
// sorts at or before it. With a/b and a/b/c in a list, the import a/b/d is tested against
// a/b/c, fails, and is taken as not in the list, although a/b is a prefix of it. A list
// where no entry is a prefix of another does not have this problem, because every entry
// between a prefix and an import that it matches has the prefix as its own.
//
// An entry ending in $ matches that one package and nothing beneath it, so it is not a
// prefix in this sense; it can still sit beneath another entry, which is reported.
func overlappingPrefixes(entries []string) [][2]string {
	var pairs [][2]string
	for _, prefix := range entries {
		if strings.HasSuffix(prefix, "$") {
			continue
		}

		for _, entry := range entries {
			if entry != prefix && strings.HasPrefix(strings.TrimSuffix(entry, "$"), prefix) {
				pairs = append(pairs, [2]string{prefix, entry})
			}
		}
	}

	return pairs
}

// globMatches reports whether a depguard files pattern matches a path beneath the repository
// root. It follows the matcher depguard uses: ** matches anything, slashes included, and *
// stops at a slash. So "dir/**/*.go" needs a directory between dir and the file, and does
// not match the files directly inside dir.
func globMatches(glob, file string) bool {
	var expr strings.Builder
	expr.WriteString("^")
	for i := 0; i < len(glob); {
		switch {
		case strings.HasPrefix(glob[i:], "**"):
			expr.WriteString(".*")
			i += 2
		case glob[i] == '*':
			expr.WriteString("[^/]*")
			i++
		default:
			expr.WriteString(regexp.QuoteMeta(glob[i : i+1]))
			i++
		}
	}
	expr.WriteString("$")

	matched, err := regexp.MatchString(expr.String(), "/repo/"+file)
	return err == nil && matched
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}

	slices.Sort(keys)
	return keys
}
