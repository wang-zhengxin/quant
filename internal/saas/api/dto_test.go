package api

import "testing"

func TestGeneRoleMapping(t *testing.T) {
	cases := map[string]string{
		"champion":   "current_best",
		"challenger": "candidate",
		"retired":    "archived",
	}
	for input, expected := range cases {
		if got := geneRoleToFrontend(input); got != expected {
			t.Fatalf("geneRoleToFrontend(%q) = %q, want %q", input, got, expected)
		}
		if got := frontendRoleToGene(expected); got != input {
			t.Fatalf("frontendRoleToGene(%q) = %q, want %q", expected, got, input)
		}
	}
}
