package main

import (
	"fmt"
	"unicode"
)

// The parser understands the parts of Web IDL that webapigen generates code
// from: interfaces (including partial ones and mixins), their attributes and
// operations, inheritance, includes statements, typedefs, and enums.
// Everything else (dictionaries, namespaces, callbacks, constants,
// constructors, iterable declarations, extended attributes, default values)
// is skipped.

type idlType struct {
	Name     string    // "DOMString", "unsigned long", "sequence", "MouseEvent", ...
	Args     []idlType // generic arguments: sequence<T>, Promise<T>, record<K, V>
	Union    []idlType
	Nullable bool
}

type idlArg struct {
	Name     string
	Type     idlType
	Optional bool
	Variadic bool
}

type idlMember struct {
	Name     string
	Kind     string // "attribute" or "operation"
	Type     idlType
	Readonly bool
	Args     []idlArg
}

type idlInterface struct {
	Name    string
	Parent  string
	Mixin   bool
	Members []idlMember
}

// idlSet is everything parsed from all IDL files, with partial interfaces
// merged and mixins included.
type idlSet struct {
	Interfaces map[string]*idlInterface
	Typedefs   map[string]idlType
	Enums      map[string]bool
	includes   [][2]string // interface, mixin
}

func newIDLSet() *idlSet {
	return &idlSet{Interfaces: map[string]*idlInterface{}, Typedefs: map[string]idlType{}, Enums: map[string]bool{}}
}

// resolveIncludes copies the members of every included mixin into the
// interface that includes it.
func (s *idlSet) resolveIncludes() {
	for _, inc := range s.includes {
		iface, mixin := s.Interfaces[inc[0]], s.Interfaces[inc[1]]
		if iface == nil || mixin == nil {
			continue
		}
		iface.Members = append(iface.Members, mixin.Members...)
	}
}

func (s *idlSet) parse(src string) error {
	p := &idlParser{toks: tokenize(src)}
	for !p.done() {
		if err := p.definition(s); err != nil {
			return err
		}
	}
	return nil
}

type idlParser struct {
	toks []string
	pos  int
}

func (p *idlParser) done() bool { return p.pos >= len(p.toks) }

func (p *idlParser) peek() string {
	if p.done() {
		return ""
	}
	return p.toks[p.pos]
}

func (p *idlParser) peekAt(n int) string {
	if p.pos+n >= len(p.toks) {
		return ""
	}
	return p.toks[p.pos+n]
}

func (p *idlParser) next() string {
	t := p.peek()
	p.pos++
	return t
}

func (p *idlParser) expect(t string) error {
	if got := p.next(); got != t {
		return fmt.Errorf("webidl: expected %q, got %q near token %d", t, got, p.pos)
	}
	return nil
}

// skipBalanced skips from an opening bracket to its matching closing one.
func (p *idlParser) skipBalanced() {
	depth := 0
	for !p.done() {
		switch p.next() {
		case "[", "(", "{", "<":
			depth++
		case "]", ")", "}", ">":
			depth--
			if depth == 0 {
				return
			}
		}
	}
}

// skipStatement skips to the ";" ending the current statement.
func (p *idlParser) skipStatement() {
	for !p.done() {
		switch p.peek() {
		case "[", "(", "{":
			p.skipBalanced()
		case ";":
			p.next()
			return
		default:
			p.next()
		}
	}
}

func (p *idlParser) skipExtendedAttributes() {
	for p.peek() == "[" {
		p.skipBalanced()
	}
}

func (p *idlParser) definition(s *idlSet) error {
	p.skipExtendedAttributes()
	switch p.peek() {
	case "interface":
		p.next()
		return p.interfaceBody(s)
	case "partial":
		p.next()
		if p.peek() == "interface" {
			p.next()
			return p.interfaceBody(s)
		}
		p.skipStatement()
	case "enum":
		p.next()
		s.Enums[p.next()] = true
		p.skipStatement()
	case "typedef":
		p.next()
		t, err := p.typ()
		if err != nil {
			return err
		}
		s.Typedefs[p.next()] = t
		return p.expect(";")
	default:
		// "A includes B;" or a definition that is not generated from.
		if p.peekAt(1) == "includes" {
			a := p.next()
			p.next()
			s.includes = append(s.includes, [2]string{a, p.next()})
			return p.expect(";")
		}
		p.skipStatement()
	}
	return nil
}

func (p *idlParser) interfaceBody(s *idlSet) error {
	mixin := false
	if p.peek() == "mixin" {
		p.next()
		mixin = true
	}
	name := p.next()
	iface := s.Interfaces[name]
	if iface == nil {
		iface = &idlInterface{Name: name, Mixin: mixin}
		s.Interfaces[name] = iface
	}
	if p.peek() == ":" {
		p.next()
		iface.Parent = p.next()
	}
	if err := p.expect("{"); err != nil {
		return err
	}
	for p.peek() != "}" {
		if p.done() {
			return fmt.Errorf("webidl: unterminated interface %s", name)
		}
		m, ok, err := p.member()
		if err != nil {
			return fmt.Errorf("webidl: %s: %w", name, err)
		}
		if ok {
			iface.Members = append(iface.Members, m)
		}
	}
	p.next()
	return p.expect(";")
}

func (p *idlParser) member() (idlMember, bool, error) {
	p.skipExtendedAttributes()
	switch p.peek() {
	case "const", "constructor", "iterable", "maplike", "setlike", "async", "static", "getter", "setter", "deleter":
		p.skipStatement()
		return idlMember{}, false, nil
	case "stringifier":
		p.next()
		if p.peek() == ";" {
			p.next()
			return idlMember{}, false, nil
		}
	case "inherit":
		p.next()
	}
	readonly := false
	if p.peek() == "readonly" {
		p.next()
		readonly = true
	}
	if p.peek() == "attribute" {
		p.next()
		t, err := p.typ()
		if err != nil {
			return idlMember{}, false, err
		}
		name := p.next()
		return idlMember{Name: name, Kind: "attribute", Type: t, Readonly: readonly}, true, p.expect(";")
	}
	if readonly {
		// "readonly maplike<...>" and the like.
		p.skipStatement()
		return idlMember{}, false, nil
	}
	t, err := p.typ()
	if err != nil {
		return idlMember{}, false, err
	}
	if p.peek() == "(" {
		// An unnamed special operation (e.g. a getter without a name).
		p.skipStatement()
		return idlMember{}, false, nil
	}
	name := p.next()
	if p.peek() != "(" {
		p.skipStatement()
		return idlMember{}, false, nil
	}
	args, err := p.arguments()
	if err != nil {
		return idlMember{}, false, err
	}
	return idlMember{Name: name, Kind: "operation", Type: t, Args: args}, true, p.expect(";")
}

func (p *idlParser) arguments() ([]idlArg, error) {
	if err := p.expect("("); err != nil {
		return nil, err
	}
	var args []idlArg
	for p.peek() != ")" {
		p.skipExtendedAttributes()
		var a idlArg
		if p.peek() == "optional" {
			p.next()
			a.Optional = true
		}
		t, err := p.typ()
		if err != nil {
			return nil, err
		}
		a.Type = t
		if p.peek() == "..." {
			p.next()
			a.Variadic = true
		}
		a.Name = p.next()
		if p.peek() == "=" {
			// Default values may be literals, "{}" or "[]"; skip them.
			p.next()
			switch p.peek() {
			case "{", "[":
				p.skipBalanced()
			default:
				p.next()
			}
		}
		args = append(args, a)
		if p.peek() == "," {
			p.next()
		}
		if p.done() {
			return nil, fmt.Errorf("unterminated argument list")
		}
	}
	p.next()
	return args, nil
}

func (p *idlParser) typ() (idlType, error) {
	p.skipExtendedAttributes()
	var t idlType
	if p.peek() == "(" {
		p.next()
		for {
			u, err := p.typ()
			if err != nil {
				return t, err
			}
			t.Union = append(t.Union, u)
			if p.peek() == "or" {
				p.next()
				continue
			}
			break
		}
		if err := p.expect(")"); err != nil {
			return t, err
		}
	} else {
		name := p.next()
		// "unsigned long long", "unrestricted double", "long long", ...
		switch name {
		case "unsigned", "unrestricted":
			name += " " + p.next()
			if name == "unsigned long" && p.peek() == "long" {
				name += " " + p.next()
			}
		case "long":
			if p.peek() == "long" {
				name += " " + p.next()
			}
		}
		t.Name = name
		if p.peek() == "<" {
			p.next()
			for p.peek() != ">" {
				a, err := p.typ()
				if err != nil {
					return t, err
				}
				t.Args = append(t.Args, a)
				if p.peek() == "," {
					p.next()
				}
			}
			p.next()
		}
	}
	if p.peek() == "?" {
		p.next()
		t.Nullable = true
	}
	return t, nil
}

// tokenize splits Web IDL into identifiers, numbers, strings, and
// punctuation, dropping comments.
func tokenize(src string) []string {
	var toks []string
	rs := []rune(src)
	for i := 0; i < len(rs); {
		c := rs[i]
		switch {
		case unicode.IsSpace(c):
			i++
		case c == '/' && i+1 < len(rs) && rs[i+1] == '/':
			for i < len(rs) && rs[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(rs) && rs[i+1] == '*':
			i += 2
			for i+1 < len(rs) && !(rs[i] == '*' && rs[i+1] == '/') {
				i++
			}
			i += 2
		case c == '"':
			j := i + 1
			for j < len(rs) && rs[j] != '"' {
				j++
			}
			toks = append(toks, string(rs[i:j+1]))
			i = j + 1
		case c == '.' && i+2 < len(rs) && rs[i+1] == '.' && rs[i+2] == '.':
			toks = append(toks, "...")
			i += 3
		case unicode.IsLetter(c) || c == '_' || unicode.IsDigit(c) || c == '-':
			number := unicode.IsDigit(c) || c == '-'
			j := i + 1
			for j < len(rs) && (unicode.IsLetter(rs[j]) || unicode.IsDigit(rs[j]) || rs[j] == '_' || rs[j] == '-' || (number && rs[j] == '.')) {
				j++
			}
			tok := string(rs[i:j])
			// A leading underscore escapes identifiers that are keywords.
			if len(tok) > 1 && tok[0] == '_' {
				tok = tok[1:]
			}
			toks = append(toks, tok)
			i = j
		default:
			toks = append(toks, string(c))
			i++
		}
	}
	return toks
}
