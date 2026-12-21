// Package coderead looks at the player's OpenTofu files and names what they use: block types,
// meta-arguments, lifecycle settings, functions, file kinds. It only reads structure, never meaning:
// whether the code is valid and what it does is for tofu to say. The story counts a fact only after
// tofu ran successfully with it.
package coderead

import (
	"path"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

// MaxExampleLines caps the code shown as an example.
const MaxExampleLines = 12

// Example is where a fact was first seen.
type Example struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Code string `json:"code"`
}

// Facts maps fact names to their first example. Fact names look like "block:moved",
// "lifecycle:prevent_destroy", "function:templatefile" or "test:mock_provider".
type Facts map[string]Example

// Names returns the fact names, sorted.
func (f Facts) Names() []string {
	out := make([]string, 0, len(f))
	for k := range f {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// IsTest says whether a fact comes from a test file.
func IsTest(fact string) bool { return strings.HasPrefix(fact, "test:") }

// Read looks at files, given as path (relative to the working directory) and content.
// Files it does not understand or cannot parse contribute nothing.
func Read(files map[string]string) Facts {
	r := &reader{facts: Facts{}, parser: hclparse.NewParser()}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names) // first example wins, so the order must be stable
	for _, n := range names {
		r.file(n, files[n])
	}
	return r.facts
}

type reader struct {
	facts  Facts
	parser *hclparse.Parser
	name   string
	src    []byte
}

func (r *reader) file(name, content string) {
	r.name, r.src = name, []byte(content)
	base := path.Base(name)
	whole := Example{File: name, Line: 1, Code: clip(content)}
	switch {
	case base == ".terraform.lock.hcl":
		r.add("file:lock", whole)
	case strings.HasSuffix(base, ".tftest.hcl"), strings.HasSuffix(base, ".tofutest.hcl"):
		r.add("file:test", whole)
		r.tests()
	case strings.HasSuffix(base, ".sym.hcl"):
		r.add("file:symbols", whole)
	case strings.HasSuffix(base, ".auto.tfvars"), strings.HasSuffix(base, ".auto.tfvars.json"):
		r.add("file:auto_tfvars", whole)
		r.add("file:tfvars", whole)
	case strings.HasSuffix(base, ".tfvars"), strings.HasSuffix(base, ".tfvars.json"):
		r.add("file:tfvars", whole)
	case strings.HasSuffix(base, ".tf.json"), strings.HasSuffix(base, ".tofu.json"):
		r.add("file:json", whole)
		r.override(base, ".tf.json", ".tofu.json")
		r.json()
	case strings.HasSuffix(base, ".tf"), strings.HasSuffix(base, ".tofu"):
		if strings.HasSuffix(base, ".tofu") {
			r.add("file:tofu", whole)
		}
		r.override(base, ".tf", ".tofu")
		r.native()
	}
}

func (r *reader) override(base string, suffixes ...string) {
	for _, s := range suffixes {
		stem := strings.TrimSuffix(base, s)
		if stem != base && (stem == "override" || strings.HasSuffix(stem, "_override")) {
			r.add("file:override", Example{File: r.name, Line: 1, Code: clip(string(r.src))})
		}
	}
}

func (r *reader) add(fact string, ex Example) {
	if _, ok := r.facts[fact]; !ok {
		r.facts[fact] = ex
	}
}

// at makes an example from a source range, extended to whole lines.
func (r *reader) at(rng hcl.Range) Example {
	start, end := rng.Start.Byte, rng.End.Byte
	if start < 0 || end > len(r.src) || start > end {
		return Example{File: r.name, Line: rng.Start.Line}
	}
	for start > 0 && r.src[start-1] != '\n' {
		start--
	}
	for end < len(r.src) && r.src[end] != '\n' {
		end++
	}
	return Example{File: r.name, Line: rng.Start.Line, Code: clip(string(r.src[start:end]))}
}

func clip(code string) string {
	lines := strings.Split(strings.TrimRight(code, "\n"), "\n")
	if len(lines) > MaxExampleLines {
		lines = append(lines[:MaxExampleLines-1], "  …")
	}
	return strings.Join(lines, "\n")
}

// --- native syntax ---

func (r *reader) native() {
	f, diags := r.parser.ParseHCL(r.src, r.name)
	if diags.HasErrors() || f == nil {
		return
	}
	body, ok := f.Body.(*hclsyntax.Body)
	if !ok {
		return
	}
	for _, b := range body.Blocks {
		r.add("block:"+b.Type, r.at(b.Range()))
		r.topBlock(b)
	}
	r.expressions(body)
}

func (r *reader) topBlock(b *hclsyntax.Block) {
	switch b.Type {
	case "terraform":
		r.terraform(b)
	case "language":
		r.child(b, "compatible_with", "language:compatible_with")
	case "provider":
		r.attrs(b, "provider:", "alias", "for_each")
	case "resource":
		if label(b, 0) == "terraform_data" {
			r.add("resource:terraform_data", r.at(b.Range()))
		}
		r.resourceLike(b)
	case "data":
		switch label(b, 0) {
		case "terraform_remote_state":
			r.add("data:terraform_remote_state", r.at(b.Range()))
		default:
			r.add("data:provider", r.at(b.Range()))
		}
		r.resourceLike(b)
	case "ephemeral":
		r.resourceLike(b)
	case "variable":
		r.attrs(b, "variable:", "type", "default", "sensitive", "nullable", "ephemeral", "deprecated")
		r.child(b, "validation", "variable:validation")
	case "output":
		r.attrs(b, "output:", "sensitive", "ephemeral", "deprecated", "depends_on")
		r.child(b, "precondition", "output:precondition")
	case "module":
		r.module(b)
	case "import":
		r.attrs(b, "import:", "for_each", "provider")
	case "removed":
		for _, l := range b.Body.Blocks {
			if l.Type != "lifecycle" {
				continue
			}
			if a, ok := l.Body.Attributes["destroy"]; ok && isFalse(a.Expr) {
				r.add("removed:keep", r.at(b.Range()))
			}
		}
	case "check":
		for _, c := range b.Body.Blocks {
			switch c.Type {
			case "data":
				r.add("check:data", r.at(b.Range()))
			case "assert":
				r.add("check:assert", r.at(b.Range()))
			}
		}
	}
}

func (r *reader) terraform(b *hclsyntax.Block) {
	r.attrs(b, "terraform:", "required_version", "experiments")
	for _, c := range b.Body.Blocks {
		switch c.Type {
		case "required_providers":
			for _, a := range c.Body.Attributes {
				if obj, ok := a.Expr.(*hclsyntax.ObjectConsExpr); ok && hasKey(obj, "version") {
					r.add("terraform:provider_version", r.at(c.Range()))
				}
			}
		case "backend":
			r.add("backend:"+label(c, 0), r.at(c.Range()))
		case "cloud":
			r.add("terraform:cloud", r.at(c.Range()))
		case "encryption":
			r.add("terraform:encryption", r.at(c.Range()))
			hclsyntax.VisitAll(c.Body, func(n hclsyntax.Node) hcl.Diagnostics {
				switch n := n.(type) {
				case *hclsyntax.Block:
					if n.Type == "fallback" {
						r.add("encryption:fallback", r.at(n.Range()))
					}
				case *hclsyntax.Attribute:
					if n.Name == "fallback" {
						r.add("encryption:fallback", r.at(n.SrcRange))
					}
				}
				return nil
			})
		}
	}
}

// resourceLike handles resource, data and ephemeral blocks.
// Their examples show the whole block: count = 4 alone says little.
func (r *reader) resourceLike(b *hclsyntax.Block) {
	whole := r.at(b.Range())
	for _, n := range []string{"count", "for_each", "depends_on", "provider"} {
		if _, ok := b.Body.Attributes[n]; ok {
			r.add("meta:"+n, whole)
		}
	}
	for _, c := range b.Body.Blocks {
		switch c.Type {
		case "lifecycle":
			r.lifecycle(c, whole)
		case "dynamic":
			r.add("dynamic", r.at(c.Range()))
		case "provisioner":
			r.add("provisioner:"+label(c, 0), r.at(c.Range()))
		case "connection":
			r.add("connection", r.at(c.Range()))
		}
	}
	hclsyntax.VisitAll(b.Body, func(n hclsyntax.Node) hcl.Diagnostics {
		if a, ok := n.(*hclsyntax.Attribute); ok && strings.HasSuffix(a.Name, "_wo") {
			r.add("attribute:write_only", r.at(a.SrcRange))
		}
		return nil
	})
}

func (r *reader) lifecycle(l *hclsyntax.Block, whole Example) {
	for name := range l.Body.Attributes {
		r.add("lifecycle:"+name, whole)
	}
	for _, c := range l.Body.Blocks {
		r.add("lifecycle:"+c.Type, whole)
	}
}

func (r *reader) module(b *hclsyntax.Block) {
	r.attrs(b, "module:", "version", "count", "for_each", "providers", "depends_on")
	for _, c := range b.Body.Blocks {
		if c.Type == "lifecycle" {
			r.lifecycle(c, r.at(b.Range()))
		}
	}
	a, ok := b.Body.Attributes["source"]
	if !ok {
		return
	}
	ex := r.at(b.Range())
	src, literal := literalString(a.Expr)
	if !literal {
		r.add("module:early_eval", ex)
		return
	}
	switch {
	case strings.HasPrefix(src, "./") || strings.HasPrefix(src, "../"):
		r.add("module:local", ex)
	case strings.HasPrefix(src, "git::") || strings.Contains(src, ".git"):
		r.add("module:git", ex)
		if strings.Contains(src, "ref=") {
			r.add("module:git_ref", ex)
		}
	default:
		r.add("module:remote", ex)
	}
}

func (r *reader) attrs(b *hclsyntax.Block, prefix string, names ...string) {
	for _, n := range names {
		if a, ok := b.Body.Attributes[n]; ok {
			r.add(prefix+n, r.at(a.SrcRange))
		}
	}
}

func (r *reader) child(b *hclsyntax.Block, typ, fact string) {
	for _, c := range b.Body.Blocks {
		if c.Type == typ {
			r.add(fact, r.at(c.Range()))
		}
	}
}

// expressions looks at every expression in the file.
func (r *reader) expressions(body *hclsyntax.Body) {
	hclsyntax.VisitAll(body, func(n hclsyntax.Node) hcl.Diagnostics {
		switch e := n.(type) {
		case *hclsyntax.ForExpr:
			r.add("expr:for", r.at(e.SrcRange))
		case *hclsyntax.SplatExpr:
			r.add("expr:splat", r.at(e.SrcRange))
		case *hclsyntax.ConditionalExpr:
			r.add("expr:conditional", r.at(e.SrcRange))
		case *hclsyntax.TemplateJoinExpr:
			r.add("expr:template_for", r.at(e.Range()))
		case *hclsyntax.FunctionCallExpr:
			if strings.HasPrefix(e.Name, "provider::") {
				r.add("function:provider", r.at(e.Range()))
			}
			r.add("function:"+e.Name, r.at(e.Range()))
		case *hclsyntax.ScopeTraversalExpr:
			r.reference(e)
		}
		return nil
	})
}

func (r *reader) reference(e *hclsyntax.ScopeTraversalExpr) {
	t := e.Traversal
	if len(t) == 0 {
		return
	}
	root := t.RootName()
	ex := r.at(e.SrcRange)
	attr := ""
	if len(t) > 1 {
		if a, ok := t[1].(hcl.TraverseAttr); ok {
			attr = a.Name
		}
	}
	switch root {
	case "var", "local", "data", "module", "each", "self", "path":
		r.add("ref:"+root, ex)
	case "count":
		if attr == "index" {
			r.add("ref:count.index", ex)
		}
	case "terraform":
		if attr == "workspace" {
			r.add("ref:terraform.workspace", ex)
		}
	default:
		// resource_type.name.attribute: a reference to a managed resource.
		if strings.Contains(root, "_") && len(t) >= 2 {
			r.add("ref:resource", ex)
		}
	}
}

// --- tests ---

func (r *reader) tests() {
	f, diags := r.parser.ParseHCL(r.src, r.name)
	if diags.HasErrors() || f == nil {
		return
	}
	body, ok := f.Body.(*hclsyntax.Body)
	if !ok {
		return
	}
	hclsyntax.VisitAll(body, func(n hclsyntax.Node) hcl.Diagnostics {
		switch n := n.(type) {
		case *hclsyntax.Block:
			switch n.Type {
			case "run", "variables", "assert", "mock_provider", "mock_resource", "mock_data",
				"override_resource", "override_data", "override_module", "provider":
				r.add("test:"+n.Type, r.at(n.Range()))
			case "module":
				r.add("test:run_module", r.at(n.Range()))
			}
		case *hclsyntax.Attribute:
			switch n.Name {
			case "expect_failures":
				r.add("test:expect_failures", r.at(n.SrcRange))
			case "command":
				if s, ok := literalTraversal(n.Expr); ok && s == "plan" {
					r.add("test:command_plan", r.at(n.SrcRange))
				}
			}
		}
		return nil
	})
}

// --- JSON syntax ---

var jsonSchema = &hcl.BodySchema{Blocks: []hcl.BlockHeaderSchema{
	{Type: "terraform"}, {Type: "language"}, {Type: "locals"},
	{Type: "provider", LabelNames: []string{"name"}},
	{Type: "variable", LabelNames: []string{"name"}},
	{Type: "output", LabelNames: []string{"name"}},
	{Type: "module", LabelNames: []string{"name"}},
	{Type: "check", LabelNames: []string{"name"}},
	{Type: "resource", LabelNames: []string{"type", "name"}},
	{Type: "data", LabelNames: []string{"type", "name"}},
	{Type: "ephemeral", LabelNames: []string{"type", "name"}},
	{Type: "moved"}, {Type: "import"}, {Type: "removed"},
}}

// json only sees which blocks there are; JSON expressions are strings tofu interprets itself.
func (r *reader) json() {
	f, diags := r.parser.ParseJSON(r.src, r.name)
	if diags.HasErrors() || f == nil {
		return
	}
	content, _, _ := f.Body.PartialContent(jsonSchema)
	for _, b := range content.Blocks {
		r.add("block:"+b.Type, r.at(b.DefRange))
		if b.Type == "data" && len(b.Labels) > 0 {
			if b.Labels[0] == "terraform_remote_state" {
				r.add("data:terraform_remote_state", r.at(b.DefRange))
			} else {
				r.add("data:provider", r.at(b.DefRange))
			}
		}
	}
}

// --- helpers ---

func label(b *hclsyntax.Block, i int) string {
	if i < len(b.Labels) {
		return b.Labels[i]
	}
	return ""
}

func hasKey(obj *hclsyntax.ObjectConsExpr, key string) bool {
	for _, it := range obj.Items {
		if k, ok := literalTraversal(it.KeyExpr); ok && k == key {
			return true
		}
	}
	return false
}

// literalTraversal reads a bare word or a string used as an object key or keyword.
func literalTraversal(e hclsyntax.Expression) (string, bool) {
	switch e := e.(type) {
	case *hclsyntax.ObjectConsKeyExpr:
		return literalTraversal(e.Wrapped)
	case *hclsyntax.ScopeTraversalExpr:
		if len(e.Traversal) == 1 {
			return e.Traversal.RootName(), true
		}
	}
	return literalString(e)
}

// literalString returns the value of a string without interpolation.
func literalString(e hclsyntax.Expression) (string, bool) {
	switch e := e.(type) {
	case *hclsyntax.TemplateExpr:
		if !e.IsStringLiteral() {
			return "", false
		}
		var sb strings.Builder
		for _, p := range e.Parts {
			lit, ok := p.(*hclsyntax.LiteralValueExpr)
			if !ok {
				return "", false
			}
			sb.WriteString(lit.Val.AsString())
		}
		return sb.String(), true
	case *hclsyntax.LiteralValueExpr:
		if e.Val.Type() == cty.String && e.Val.IsKnown() && !e.Val.IsNull() {
			return e.Val.AsString(), true
		}
	}
	return "", false
}

func isFalse(e hclsyntax.Expression) bool {
	if lit, ok := e.(*hclsyntax.LiteralValueExpr); ok && lit.Val.Type() == cty.Bool && !lit.Val.IsNull() {
		return lit.Val.False()
	}
	return false
}
