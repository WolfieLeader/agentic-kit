package kubernetes

import (
	"cmp"
	"fmt"
	"slices"
)

// Finding is one thing a check reports.
type Finding struct {
	// Path is the file, relative to the top of the repository: a manifest,
	// or the chart template an object of a render comes from.
	Path string
	// Line is the line of the object in Path, or 0 when the tool does not
	// say, as for a chart render.
	Line int
	// Check is the check's name, as decisions.yaml and exceptions spell it.
	Check string
	// Object is the object, as Kind/name or Kind/namespace/name; empty for a
	// finding about a file.
	Object string
	// Render names the values file of the chart render the finding is in;
	// empty outside charts.
	Render  string
	Message string
}

func (f Finding) String() string {
	at := f.Path
	if f.Line > 0 {
		at = fmt.Sprintf("%s:%d", at, f.Line)
	}

	s := fmt.Sprintf("%s: %s: %s", at, f.Check, f.Message)
	if f.Object != "" {
		s += " (" + f.Object + ")"
	}

	if f.Render != "" {
		s += " [render: " + f.Render + "]"
	}

	return s
}

// sortFindings orders findings by file, line and check, and drops repeats.
func sortFindings(found []Finding) []Finding {
	slices.SortFunc(found, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Check, b.Check),
			cmp.Compare(a.Object, b.Object), cmp.Compare(a.Render, b.Render), cmp.Compare(a.Message, b.Message))
	})

	return slices.Compact(found)
}

// nodeAgent names the case where a Pod Security check's fix is wrong: a node
// agent, such as a log shipper or a metrics exporter of the node, reads the
// host on purpose.
const nodeAgent = "a node agent that needs the host takes an exception with its reason"

// notes name the case where the fix a finding states is wrong, found by
// applying each fix to public charts (README.md, "How the checks were tried").
var notes = map[string]string{
	"duplicate-object":                            "files of a folder that are applied one at a time, as alternatives, go in folders of their own",
	"latest-tag":                                  "an image name that a deploy step replaces takes an exception",
	"no-read-only-root-fs":                        "a container that writes to its file system also needs an emptyDir volume mounted where it writes",
	podSecurityPrefix + "runAsNonRoot":            "an image whose user is root also needs runAsUser set to another UID",
	podSecurityPrefix + "capabilities_restricted": "a container that binds a port below 1024 adds NET_BIND_SERVICE back",
	podSecurityPrefix + "hostNamespaces":          nodeAgent,
	podSecurityPrefix + "hostPorts":               nodeAgent,
	podSecurityPrefix + "privileged":              nodeAgent,
	podSecurityPrefix + "restrictedVolumes":       nodeAgent,
	podSecurityPrefix + "runAsUser":               nodeAgent,
	podSecurityPrefix + "windowsHostProcess":      nodeAgent,
}

// noted adds to each finding the case where its fix is wrong.
func noted(found []Finding) []Finding {
	for i := range found {
		if note := notes[found[i].Check]; note != "" {
			found[i].Message += "; " + note
		}
	}

	return found
}
