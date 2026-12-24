package cli

import (
	"strconv"
	"strings"
)

// parsed holds the result of parsing command flags and positional arguments.
type parsed struct {
	flags   map[string][]string
	present map[string]bool
	pos     []string
}

func newParsed() *parsed {
	return &parsed{flags: map[string][]string{}, present: map[string]bool{}}
}

func (p *parsed) has(name string) bool { return p.present[name] }

func (p *parsed) str(name string) string {
	v := p.flags[name]
	if len(v) == 0 {
		return ""
	}
	return v[len(v)-1]
}

func (p *parsed) strs(name string) []string { return p.flags[name] }

func (p *parsed) intVal(name string) (int, bool, error) {
	if !p.present[name] {
		return 0, false, nil
	}
	v := p.str(name)
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, false, usageErr("flag --%s expects an integer, got %q", name, v)
	}
	return n, true, nil
}

func (p *parsed) setFlag(def FlagDef, value string) {
	key := canonicalFlagName(def.Name)
	if def.Type == "string[]" {
		p.flags[key] = append(p.flags[key], value)
	} else if def.Type == "bool" {
		p.flags[key] = []string{value}
	} else {
		p.flags[key] = []string{value}
	}
	p.present[key] = true
}

func lookupFlag(defs []FlagDef, token string) (FlagDef, bool) {
	for _, d := range defs {
		if d.Name == token {
			return d, true
		}
		for _, a := range d.Aliases {
			if a == token {
				return d, true
			}
		}
	}
	return FlagDef{}, false
}

// parseFlags parses args using the given flag definitions. Unknown flags,
// missing values and enum/type violations return INVALID_ARGUMENT errors.
func parseFlags(args []string, defs []FlagDef) (*parsed, error) {
	p := newParsed()
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			p.pos = append(p.pos, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			p.pos = append(p.pos, arg)
			continue
		}
		token := arg
		inline := ""
		hasInline := false
		if idx := strings.IndexByte(arg, '='); idx >= 0 {
			token = arg[:idx]
			inline = arg[idx+1:]
			hasInline = true
		}
		def, ok := lookupFlag(defs, token)
		if !ok {
			return nil, newErr("UNKNOWN_FLAG", 1, "unknown flag: %s", token).
				withHint("see the command flags with: kantick help --json")
		}
		if def.Type == "bool" {
			val := "true"
			if hasInline {
				b, err := strconv.ParseBool(inline)
				if err != nil {
					return nil, usageErr("flag %s expects true/false, got %q", token, inline)
				}
				val = strconv.FormatBool(b)
			}
			p.setFlag(def, val)
			continue
		}
		var value string
		if hasInline {
			value = inline
		} else {
			if i+1 >= len(args) {
				return nil, newErr("MISSING_FLAG_VALUE", 1, "flag %s requires a value", token)
			}
			next := args[i+1]
			if strings.HasPrefix(next, "-") && next != "-" {
				// Allow negative numbers for int flags; otherwise the next token
				// looks like another flag and the value is missing.
				if _, err := strconv.Atoi(next); def.Type != "int" || err != nil {
					return nil, newErr("MISSING_FLAG_VALUE", 1, "flag %s requires a value", token)
				}
			}
			i++
			value = args[i]
		}
		if def.Type == "int" {
			if _, err := strconv.Atoi(value); err != nil {
				return nil, usageErr("flag %s expects an integer, got %q", token, value)
			}
		}
		if len(def.Enum) > 0 {
			valid := false
			for _, e := range def.Enum {
				if value == e {
					valid = true
					break
				}
			}
			if !valid {
				cs := make([]choice, 0, len(def.Enum))
				for i, e := range def.Enum {
					cs = append(cs, choice{ID: int64(i + 1), Name: e})
				}
				return nil, newErr("INVALID_ARGUMENT", 1, "invalid value %q for %s", value, def.Name).
					withHint("allowed values: %s", strings.Join(def.Enum, ", ")).
					withChoices(cs)
			}
		}
		p.setFlag(def, value)
	}
	return p, nil
}

// mergeParsed merges flags parsed before the command path into the final
// parsed result (command-line order kept: pre flags first).
func mergeParsed(pre, post *parsed) *parsed {
	out := newParsed()
	for k, vs := range pre.flags {
		out.flags[k] = append(out.flags[k], vs...)
	}
	for k, v := range pre.present {
		if v {
			out.present[k] = true
		}
	}
	for k, vs := range post.flags {
		out.flags[k] = append(out.flags[k], vs...)
	}
	for k, v := range post.present {
		if v {
			out.present[k] = true
		}
	}
	out.pos = post.pos
	return out
}
