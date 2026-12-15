package docker

import (
	"encoding/json/v2"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Image is an image a deployed build or a Compose service pulls from a
// registry, and where the repository names it.
type Image struct {
	File string
	Line int
	Ref  string
}

// vulnerabilityID matches the ids of OSV records, such as GHSA-xxxx-xxxx-xxxx,
// CVE-2026-1234 or DEBIAN-CVE-2026-1234: no rule name of the kit has a dash
// after capitals.
var vulnerabilityID = regexp.MustCompile(`^[A-Z][A-Z0-9]*(-[A-Za-z0-9.:]+)+$`)

// ImageScanArgs are the arguments of osv-scanner v2.7.1 that scan one image:
// it pulls the image with docker when it is not there and reads its packages
// (`osv-scanner scan image --help`). --config on standard input, which the
// caller leaves empty, keeps it from reading an osv-scanner.toml, whose
// ignores would lift findings outside agentic-kit.yaml. An image with no
// package osv-scanner knows has nothing to report.
func ImageScanArgs(ref string) []string {
	return []string{"scan", "image", "--format=json", "--config=/dev/stdin", "--allow-no-lockfiles", ref}
}

// osvPackage is a package osv-scanner found in an image, as its JSON names it.
type osvPackage struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	Ecosystem string `json:"ecosystem"`
}

// osvVulnerability is an OSV record osv-scanner found for a package.
type osvVulnerability struct {
	ID       string `json:"id"`
	Affected []struct {
		Package osvPackage `json:"package"`
		Ranges  []struct {
			Events []struct {
				Fixed string `json:"fixed"`
			} `json:"events"`
		} `json:"ranges"`
	} `json:"affected"`
}

// fixes returns the versions that fix v for the package p: those of its own
// name and ecosystem, such as Debian:13, never those of another release.
func (v *osvVulnerability) fixes(p osvPackage) []string {
	var fixed []string

	for _, a := range v.Affected {
		if a.Package.Name != p.Name || a.Package.Ecosystem != p.Ecosystem {
			continue
		}

		for _, r := range a.Ranges {
			for _, e := range r.Events {
				if e.Fixed != "" && !slices.Contains(fixed, e.Fixed) {
					fixed = append(fixed, e.Fixed)
				}
			}
		}
	}

	return fixed
}

// Vulnerabilities reads what osv-scanner printed for an image and returns
// a finding for each vulnerability its own distribution or registry has
// fixed: moving the image to a release with the fix removes it. A
// vulnerability with no fix for the package has nothing to move to, and is
// left out.
func Vulnerabilities(img Image, printed []byte) ([]Finding, error) {
	var out struct {
		Results []struct {
			Packages []struct {
				Package         osvPackage         `json:"package"`
				Vulnerabilities []osvVulnerability `json:"vulnerabilities"`
			} `json:"packages"`
		} `json:"results"`
	}

	if err := json.Unmarshal(printed, &out); err != nil {
		return nil, fmt.Errorf("read osv-scanner's findings for %s: %w", img.Ref, err)
	}

	var findings []Finding

	for _, result := range out.Results {
		for _, p := range result.Packages {
			for _, v := range p.Vulnerabilities {
				fixed := v.fixes(p.Package)

				f := Finding{
					File: img.File, Line: img.Line, Rule: v.ID,
					Message: fmt.Sprintf("image %s: %s %s (%s) is fixed in %s: move the image to a release with the fix",
						img.Ref, p.Package.Name, p.Package.Version, p.Package.Ecosystem, strings.Join(fixed, ", ")),
				}

				if len(fixed) > 0 && !slices.ContainsFunc(findings, func(o Finding) bool { return o.Rule == f.Rule && o.Message == f.Message }) {
					findings = append(findings, f)
				}
			}
		}
	}

	return findings, nil
}
