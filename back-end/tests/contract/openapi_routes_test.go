package contract_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"devkurt/back-end/src/app"
)

const openAPIPath = "../../../openapi.yaml"

var httpMethods = map[string]bool{
	"get": true, "put": true, "post": true, "delete": true,
	"patch": true, "head": true, "options": true, "trace": true,
}

func contractRoutes(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(openAPIPath)
	if err != nil {
		t.Fatalf("read %s: %v", openAPIPath, err)
	}
	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse %s: %v", openAPIPath, err)
	}
	var routes []string
	for path, item := range doc.Paths {
		for key := range item {
			if httpMethods[key] {
				routes = append(routes, strings.ToUpper(key)+" "+path)
			}
		}
	}
	slices.Sort(routes)
	return routes
}

func routerRoutes() []string {
	var routes []string
	for pattern := range app.AuthRoutes(nil) {
		routes = append(routes, pattern)
	}
	for pattern := range app.APIRoutes(nil, nil, nil) {
		routes = append(routes, pattern)
	}
	slices.Sort(routes)
	return routes
}

func TestOpenAPIMatchesRouter(t *testing.T) {
	spec, router := contractRoutes(t), routerRoutes()

	for _, r := range router {
		if !slices.Contains(spec, r) {
			t.Errorf("route %q is served but missing from openapi.yaml", r)
		}
	}
	for _, r := range spec {
		if !slices.Contains(router, r) {
			t.Errorf("route %q is in openapi.yaml but not served", r)
		}
	}
}
