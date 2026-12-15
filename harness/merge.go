package harness

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

// manifestKey is the key of a JSON file the kit writes into that says
// which entries are the kit's: for each list it shares with the project,
// how many entries at its head; for each object, the names of its members.
// Claude Code's settings allow keys of their own at the top
// (www.schemastore.org/claude-code-settings.json: additionalProperties),
// and not inside a permission rule or a hook, so the marks sit apart.
const manifestKey = "//kit"

// member is one name and value of a JSON object, in the file's order.
type member struct {
	name  string
	value jsontext.Value
}

// object is a JSON object that keeps its order, so a merge moves nothing
// the project wrote.
type object []member

func parseObject(data []byte) (object, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(data))

	tok, err := dec.ReadToken()
	if err != nil {
		return nil, err
	}

	if tok.Kind() != '{' {
		return nil, errors.New("not a JSON object")
	}

	var o object

	for dec.PeekKind() != '}' {
		tok, err := dec.ReadToken()
		if err != nil {
			return nil, err
		}

		// The token is void after the next read.
		name := tok.String()

		value, err := dec.ReadValue()
		if err != nil {
			return nil, err
		}

		o = append(o, member{name, bytes.Clone(value)})
	}

	if _, err = dec.ReadToken(); err != nil {
		return nil, err
	}

	return o, nil
}

func (o object) get(name string) (jsontext.Value, bool) {
	i := slices.IndexFunc(o, func(m member) bool { return m.name == name })
	if i < 0 {
		return nil, false
	}

	return o[i].value, true
}

func (o object) value() (jsontext.Value, error) {
	var b bytes.Buffer

	enc := jsontext.NewEncoder(&b)
	if err := enc.WriteToken(jsontext.BeginObject); err != nil {
		return nil, err
	}

	for _, m := range o {
		if err := enc.WriteToken(jsontext.String(m.name)); err != nil {
			return nil, err
		}

		if err := enc.WriteValue(m.value); err != nil {
			return nil, err
		}
	}

	if err := enc.WriteToken(jsontext.EndObject); err != nil {
		return nil, err
	}

	return b.Bytes(), nil
}

// manifest is what the kit owns in a file: counts of list heads and names
// of object members, by the dotted path of the list or object.
type manifest struct {
	counts map[string]int
	names  map[string][]string
	// whole says the file is an earlier kit's, which owned it whole.
	whole bool
}

func (m *manifest) count(path string) int {
	if m.whole {
		return math.MaxInt
	}

	return m.counts[path]
}

func (m *manifest) owns(path, name string) bool {
	return m.whole || slices.Contains(m.names[path], name)
}

func readManifest(have object) (*manifest, error) {
	m := &manifest{counts: map[string]int{}, names: map[string][]string{}}

	raw, ok := have.get(manifestKey)
	if !ok {
		// A file an earlier kit owned whole carries its marker and no
		// manifest.
		marker, _ := have.get("//")
		m.whole = bytes.Contains(marker, []byte(markedBy))

		return m, nil
	}

	entries, err := parseObject(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", manifestKey, err)
	}

	for _, e := range entries {
		var n int
		if json.Unmarshal(e.value, &n) == nil {
			m.counts[e.name] = n

			continue
		}

		var names []string
		if err := json.Unmarshal(e.value, &names); err != nil {
			return nil, fmt.Errorf("%s: %s is neither a count nor a list of names", manifestKey, e.name)
		}

		m.names[e.name] = names
	}

	return m, nil
}

func (m *manifest) value() (jsontext.Value, error) {
	var o object

	paths := append(sortedKeys(m.counts), sortedKeys(m.names)...)
	for _, p := range paths {
		var (
			v   []byte
			err error
		)

		if n, ok := m.counts[p]; ok {
			v, err = json.Marshal(n)
		} else {
			v, err = json.Marshal(m.names[p])
		}

		if err != nil {
			return nil, err
		}

		o = append(o, member{p, v})
	}

	return o.value()
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	return keys
}

// merger puts the kit's entries into a JSON file the project shares. The
// kit owns its keys whose values hold no list, whole. A list it puts at the
// head, and the project's entries follow. An object named in byName it
// owns member by member.
type merger struct {
	byName []string
	old    *manifest
	now    *manifest
}

// mergeJSON returns the file with the kit's entries in it and the project's
// kept: the kit's keys first in the kit's order, with the manifest after
// the marker, then the project's keys in theirs. It also says whether the
// kit owns an entry in it.
func mergeJSON(have, want []byte, byName ...string) ([]byte, bool, error) {
	kit, err := parseObject(want)
	if err != nil {
		return nil, false, fmt.Errorf("the kit's rendering: %w", err)
	}

	var project object
	if len(bytes.TrimSpace(have)) > 0 {
		if project, err = parseObject(have); err != nil {
			return nil, false, err
		}
	}

	old, err := readManifest(project)
	if err != nil {
		return nil, false, err
	}

	m := &merger{byName: byName, old: old, now: &manifest{counts: map[string]int{}, names: map[string][]string{}}}

	merged, err := m.object("", project, kit)
	if err != nil {
		return nil, false, err
	}

	own, err := m.now.value()
	if err != nil {
		return nil, false, err
	}

	// The manifest goes after the marker, which comes first.
	merged = slices.Insert(merged, min(1, len(merged)), member{manifestKey, own})

	data, err := merged.value()
	if err != nil {
		return nil, false, err
	}

	out, err := marshal(data)

	return out, len(m.now.counts)+len(m.now.names) > 0, err
}

// object merges one level: the kit's members, then the project's that are
// not the kit's.
func (m *merger) object(prefix string, project, kit object) (object, error) {
	var out object

	for _, k := range kit {
		path := prefix + k.name
		have, ok := project.get(k.name)

		v, err := m.entry(path, have, ok, k.value)
		if err != nil {
			return nil, err
		}

		if v != nil {
			out = append(out, member{k.name, v})
		}
	}

	for _, p := range project {
		if p.name == manifestKey || slices.ContainsFunc(kit, func(k member) bool { return k.name == p.name }) {
			continue
		}

		// The kit's entries of a list or object it no longer writes go.
		v, err := m.entry(prefix+p.name, p.value, true, nil)
		if err != nil {
			return nil, err
		}

		if v != nil {
			out = append(out, member{p.name, v})
		}
	}

	return out, nil
}

// entry merges one member. kit is nil when the kit no longer writes it.
func (m *merger) entry(path string, have jsontext.Value, ok bool, kit jsontext.Value) (jsontext.Value, error) {
	shape := kit
	if shape == nil {
		shape = have
	}

	switch {
	case slices.Contains(m.byName, path):
		return m.named(path, have, ok, kit)
	case shape.Kind() == '[':
		return m.list(path, have, ok, kit)
	case shape.Kind() == '{' && holdsLists(shape):
		var project, ours object

		if ok && have.Kind() == '{' {
			var err error
			if project, err = parseObject(have); err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
		}

		if kit != nil {
			var err error
			if ours, err = parseObject(kit); err != nil {
				return nil, err
			}
		}

		out, err := m.object(path+".", project, ours)
		if err != nil || len(out) == 0 {
			return nil, err
		}

		return out.value()
	case kit == nil:
		return have, nil
	}

	return kit, nil
}

// holdsLists reports whether an object has a list as a member's value.
func holdsLists(v jsontext.Value) bool {
	o, err := parseObject(v)
	if err != nil {
		return false
	}

	return slices.ContainsFunc(o, func(m member) bool { return m.value.Kind() == '[' })
}

// list puts the kit's entries at the head of a list and the project's
// after them, without the kit's old head and without repeats.
func (m *merger) list(path string, have jsontext.Value, ok bool, kit jsontext.Value) (jsontext.Value, error) {
	var ours, theirs []jsontext.Value

	if kit != nil {
		if err := json.Unmarshal(kit, &ours); err != nil {
			return nil, err
		}
	}

	if ok {
		if err := json.Unmarshal(have, &theirs); err != nil {
			return nil, fmt.Errorf("%s is not a list: %w", path, err)
		}

		theirs = theirs[min(m.old.count(path), len(theirs)):]
	}

	if len(ours) > 0 {
		m.now.counts[path] = len(ours)
	}

	out := slices.Clone(ours)

	for _, t := range theirs {
		if !slices.ContainsFunc(ours, func(o jsontext.Value) bool { return same(o, t) }) {
			out = append(out, t)
		}
	}

	if len(out) == 0 {
		return nil, nil
	}

	return json.Marshal(out)
}

// named puts the kit's members in an object and keeps the project's. A
// member of the project's with the name of one of the kit's is an error:
// the kit would overwrite it.
func (m *merger) named(path string, have jsontext.Value, ok bool, kit jsontext.Value) (jsontext.Value, error) {
	var ours, theirs object

	if kit != nil {
		var err error
		if ours, err = parseObject(kit); err != nil {
			return nil, err
		}
	}

	if ok {
		var err error
		if theirs, err = parseObject(have); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}

	out := slices.Clone(ours)

	var taken []string

	for _, t := range theirs {
		switch {
		case m.old.owns(path, t.name):
		case slices.ContainsFunc(ours, func(o member) bool { return o.name == t.name }):
			taken = append(taken, t.name)
		default:
			out = append(out, t)
		}
	}

	if len(taken) > 0 {
		return nil, fmt.Errorf("%s holds %s of the project's, and the kit writes an entry of that name: rename the project's",
			path, strings.Join(taken, ", "))
	}

	for _, o := range ours {
		m.now.names[path] = append(m.now.names[path], o.name)
	}

	if len(out) == 0 {
		return nil, nil
	}

	return out.value()
}

// same compares two JSON values as values, so white space does not count.
func same(a, b jsontext.Value) bool {
	x, y := jsontext.Value(bytes.Clone(a)), jsontext.Value(bytes.Clone(b))

	return x.Compact() == nil && y.Compact() == nil && bytes.Equal(x, y)
}
