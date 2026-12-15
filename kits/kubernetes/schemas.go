package kubernetes

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// extractSchemas writes the vendored schemas into the folder, one file per
// kind, named as kubeconform's {{ .ResourceKind }}{{ .KindSuffix }}.json
// finds them.
func extractSchemas(root *os.Root) error {
	zr, err := gzip.NewReader(bytes.NewReader(schemaArchive))
	if err != nil {
		return fmt.Errorf("read the vendored schemas: %w", err)
	}

	tr := tar.NewReader(zr)

	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("read the vendored schemas: %w", err)
		}

		if header.Typeflag != tar.TypeReg || !VendoredSchema(header.Name) {
			return fmt.Errorf("the vendored schemas hold %q, which is no schema of a kind", header.Name)
		}

		data, err := io.ReadAll(tr)
		if err != nil {
			return err
		}

		// The root refuses a name that leaves the folder.
		if err = root.WriteFile(header.Name, data, 0o600); err != nil {
			return err
		}
	}
}

// crdSchemaName is where kubeconform finds the schema of a custom resource:
// the second -schema-location the run passes.
const crdSchemaName = "{{ .Group }}/{{ .ResourceKind }}-{{ .ResourceAPIVersion }}.json"

// writeCRDSchemas writes a strict JSON schema for each version of each
// CustomResourceDefinition among the objects, so that kubeconform checks the
// custom resources the repository defines as strictly as the built-in kinds.
func writeCRDSchemas(objects []*object, root *os.Root) error {
	for _, o := range objects {
		if o.kind == "CustomResourceDefinition" && o.apiVersion == "apiextensions.k8s.io/v1" {
			if err := writeCRDSchema(o, root); err != nil {
				return fmt.Errorf("%s: %s: %w", o.path, o.id(), err)
			}
		}
	}

	return nil
}

func writeCRDSchema(o *object, root *os.Root) error {
	group, _ := lookup(o.data, "spec", "group").(string)
	kind, _ := lookup(o.data, "spec", "names", "kind").(string)
	versions, _ := lookup(o.data, "spec", "versions").([]any)

	// kubeconform finds the schema of a kind it has no schema for by these.
	if group == "" || kind == "" {
		return nil
	}

	for _, entry := range versions {
		version, _ := entry.(map[string]any)
		name, _ := version["name"].(string)

		schema, _ := lookup(version, "schema", "openAPIV3Schema").(map[string]any)
		if name == "" || schema == nil {
			continue
		}

		data, err := json.Marshal(crdSchema(schema), json.Deterministic(true))
		if err != nil {
			return err
		}

		if err = root.MkdirAll(group, 0o700); err != nil {
			return err
		}

		if err = root.WriteFile(group+"/"+strings.ToLower(kind)+"-"+name+".json", data, 0o600); err != nil {
			return err
		}
	}

	return nil
}

// crdSchema turns the OpenAPI schema of a CRD version into the JSON schema
// kubeconform validates with, strict as the built-in kinds' standalone
// strict schemas are: an object with properties takes no other key, unless
// the CRD keeps unknown fields. The root takes apiVersion, kind and metadata,
// which a CRD's schema may leave out.
func crdSchema(schema map[string]any) map[string]any {
	root := strictObject(schema)

	properties, _ := root["properties"].(map[string]any)
	if properties == nil {
		properties = map[string]any{}
		root["properties"] = properties
	}

	for key, value := range map[string]any{
		"apiVersion": map[string]any{"type": "string"},
		"kind":       map[string]any{"type": "string"},
		"metadata":   map[string]any{"type": "object"},
	} {
		if _, has := properties[key]; !has {
			properties[key] = value
		}
	}

	if _, has := root["additionalProperties"]; !has && root["x-kubernetes-preserve-unknown-fields"] != true {
		root["additionalProperties"] = false
	}

	return root
}

// strictSchema applies what Kubernetes' structural schemas mean to a schema
// and every schema in it, in the terms of JSON schema draft 4
// (k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/types_jsonschema.go).
func strictSchema(value any) any {
	if v, isSchema := value.(map[string]any); isSchema {
		return strictObject(v)
	}

	return value
}

func strictObject(v map[string]any) map[string]any {
	out := make(map[string]any, len(v))

	for key, inner := range v {
		switch key {
		case "properties", "patternProperties", "definitions":
			named, _ := inner.(map[string]any)
			schemas := make(map[string]any, len(named))

			for name, schema := range named {
				schemas[name] = strictSchema(schema)
			}

			out[key] = schemas
		case "allOf", "anyOf", "oneOf":
			list, _ := inner.([]any)
			schemas := make([]any, len(list))

			for i, schema := range list {
				schemas[i] = strictSchema(schema)
			}

			out[key] = schemas
		case "items", "additionalProperties", "not":
			out[key] = strictSchema(inner)
		default:
			out[key] = inner
		}
	}

	_, hasProperties := out["properties"]
	_, hasAdditional := out["additionalProperties"]

	if hasProperties && !hasAdditional && out["x-kubernetes-preserve-unknown-fields"] != true {
		out["additionalProperties"] = false
	}

	if out["x-kubernetes-int-or-string"] == true || out["format"] == "int-or-string" {
		delete(out, "type")
		delete(out, "format")
		out["oneOf"] = []any{map[string]any{"type": "string"}, map[string]any{"type": "integer"}}
	}

	if out["nullable"] == true {
		if kind, isString := out["type"].(string); isString {
			out["type"] = []any{kind, "null"}
		}
	}

	return out
}
