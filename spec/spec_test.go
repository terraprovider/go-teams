package spec

import "testing"

func TestSetIdentityInBody(t *testing.T) {
	set := SetIdentityInBody()
	for _, pn := range []string{"TeamsTranslationRule", "OnlineVoiceRoute", "TenantDialPlan", "TenantFederationSettings"} {
		if !set[pn] {
			t.Errorf("%s missing: its Set goes through Set-CsConfigurationModern", pn)
		}
	}
	// Policy Administration (MPA) types keep Identity out of the body.
	for _, pn := range []string{"TeamsMeetingPolicy", "TeamsMessagingPolicy"} {
		if set[pn] {
			t.Errorf("%s listed, but its Set is an MPA cmdlet", pn)
		}
	}
	for pn := range set {
		if pn == "" || pn[0] == '#' {
			t.Errorf("bad entry %q", pn)
		}
	}
}
