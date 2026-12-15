package kubernetes

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v4"
)

// object is one Kubernetes object of a manifest or of a chart render.
type object struct {
	// path is the file the object comes from, relative to the top of the
	// repository; for a render, the chart template.
	path string
	// line is the object's line in path; 0 in a render, where the template's
	// line is lost.
	line int
	// unit is the group of objects that are applied together: a folder of
	// manifests, or one render of a chart. Checks across objects stay in it.
	unit string
	// render is the values file of a chart render, or the chart's own
	// values.yaml; empty for a manifest.
	render     string
	apiVersion string
	kind       string
	namespace  string
	name       string
	data       map[string]any
}

// id is the object as findings and exceptions name it.
func (o *object) id() string {
	if o.namespace == "" {
		return o.kind + "/" + o.name
	}

	return o.kind + "/" + o.namespace + "/" + o.name
}

// group is the API group of the object, empty for the core group.
func (o *object) group() string {
	group, _, found := strings.Cut(o.apiVersion, "/")
	if !found {
		return ""
	}

	return group
}

func (o *object) finding(check, message string) Finding {
	return Finding{Path: o.path, Line: o.line, Check: check, Object: o.id(), Render: o.render, Message: message}
}

// looksLikeManifest matches a file that has a top-level apiVersion and kind,
// as a manifest does, when it is no YAML the kit can read.
var (
	topAPIVersion = regexp.MustCompile(`(?m)^apiVersion:`)
	topKind       = regexp.MustCompile(`(?m)^kind:`)
)

func looksLikeManifest(data []byte) bool {
	return topAPIVersion.Match(data) && topKind.Match(data)
}

// parseObjects reads the objects of a YAML stream, with the line each starts
// on. A document that is no object is left out; the items of a List are
// objects of their own. It returns no object for a stream that holds none.
func parseObjects(path string, data []byte) ([]object, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))

	var objects []object

	for {
		var doc yaml.Node

		err := dec.Decode(&doc)
		if errors.Is(err, io.EOF) {
			return objects, nil
		}

		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}

		if len(doc.Content) == 0 {
			continue
		}

		found, err := nodeObjects(path, doc.Content[0])
		if err != nil {
			return nil, err
		}

		objects = append(objects, found...)
	}
}

// nodeObjects reads the object a mapping holds, or the items of a List.
func nodeObjects(path string, node *yaml.Node) ([]object, error) {
	if node.Kind != yaml.MappingNode {
		return nil, nil
	}

	var data map[string]any
	if err := node.Decode(&data); err != nil {
		return nil, fmt.Errorf("%s:%d: %w", path, node.Line, err)
	}

	apiVersion, _ := data["apiVersion"].(string)
	kind, _ := data["kind"].(string)

	if apiVersion == "" || kind == "" {
		return nil, nil
	}

	// kubectl applies the items of a List one by one, and kubeconform checks
	// them so (pkg/resource/resource.go).
	if strings.HasSuffix(kind, "List") {
		if items := mapValue(node, "items"); items != nil && items.Kind == yaml.SequenceNode {
			var objects []object

			for _, item := range items.Content {
				found, err := nodeObjects(path, item)
				if err != nil {
					return nil, err
				}

				objects = append(objects, found...)
			}

			return objects, nil
		}
	}

	o := object{path: path, line: node.Line, apiVersion: apiVersion, kind: kind, data: data}
	o.namespace, _ = lookup(data, "metadata", "namespace").(string)
	o.name, _ = lookup(data, "metadata", "name").(string)

	if o.name == "" {
		o.name, _ = lookup(data, "metadata", "generateName").(string)
	}

	return []object{o}, nil
}

// mapValue returns the value of key in a mapping node.
func mapValue(node *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}

	return nil
}

// lookup returns the value at a path of keys, or nil.
func lookup(data map[string]any, keys ...string) any {
	var value any = data

	for _, key := range keys {
		m, ok := value.(map[string]any)
		if !ok {
			return nil
		}

		value = m[key]
	}

	return value
}

// renderSource is the comment helm template puts before each document it
// renders: the template it comes from, under the chart's name.
var (
	renderSeparator = regexp.MustCompile(`(?m)^---[ \t]*$`)
	renderSource    = regexp.MustCompile(`(?m)^# Source: (.+)$`)
)

// parseRender reads the objects of a chart render. Each document's path is
// the template it comes from: the chart's folder joined with the Source
// comment, less the chart's name. Helm prints the comment once per template,
// so the later documents of a template, and a file of crds that starts with
// ---, have none: they take the one before.
func parseRender(chartDir, chartName string, rendered []byte) ([]object, error) {
	var (
		objects []object
		path    string
	)

	for _, doc := range renderSeparator.Split(string(rendered), -1) {
		if source := renderSource.FindStringSubmatch(doc); source != nil {
			path = chartDir + "/" + strings.TrimPrefix(strings.TrimSpace(source[1]), chartName+"/")
		}

		if path == "" {
			if strings.TrimSpace(doc) != "" {
				return nil, fmt.Errorf("%s: helm template printed a document before any Source comment", chartDir)
			}

			continue
		}

		found, err := parseObjects(path, []byte(doc))
		if err != nil {
			return nil, err
		}

		for i := range found {
			found[i].line = 0
		}

		objects = append(objects, found...)
	}

	return objects, nil
}
