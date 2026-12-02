package main

import (
	"strings"
	"testing"

	"github.com/terraprovider/go-teams/spec"
)

func TestPolicyOpIdentityInBody(t *testing.T) {
	cases := []struct {
		verb, policy string
		want         bool
	}{
		{"Set", "TeamsTranslationRule", true},
		{"New", "TeamsTranslationRule", false},
		{"Remove", "TeamsTranslationRule", false},
		{"Set", "TeamsMeetingPolicy", false},
	}
	for _, tc := range cases {
		op := policyOp(spec.Cmdlet{Cmdlet: tc.verb + "-Cs" + tc.policy, Verb: tc.verb}, tc.policy)
		if got := strings.Contains(op, "IdentityInBody: true"); got != tc.want {
			t.Errorf("%s %s: IdentityInBody = %v, want %v (%s)", tc.verb, tc.policy, got, tc.want, op)
		}
	}
}
