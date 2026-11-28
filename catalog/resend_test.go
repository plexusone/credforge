package catalog_test

import (
	"strings"
	"testing"

	"github.com/plexusone/systemspec-credential/credspec"

	"github.com/plexusone/credforge/catalog"
)

// deployment is the part of a credential only its deployment knows.
func deployment() credspec.Credential {
	return credspec.Credential{
		ID: "example-app/prod/SMTP_PASSWORD", Name: "SMTP_PASSWORD",
		System: "example-app", Environment: "prod", Status: credspec.StatusPlanned, Owner: "operator",
		Stores:    []credspec.Store{{Type: credspec.StoreAWSSSM, Role: credspec.RolePrimary, Path: "/example-app/prod/SMTP_PASSWORD"}},
		Consumers: []credspec.Consumer{{System: "example-app", Component: "sign-in mail", Via: "env SMTP_PASSWORD"}},
		Handling:  credspec.Handling{Generate: credspec.ActorHuman, Distribute: credspec.ActorHuman, Rotate: credspec.ActorHuman},
	}
}

func TestResend(t *testing.T) {
	domain := catalog.ResendDomain{Account: "example", Domain: "mail.example.com"}.Prerequisite(credspec.Prerequisite{
		ID: "example-app/resend-sending-domain", System: "example-app", Status: credspec.StatusPlanned,
	})
	key := catalog.ResendKey{Account: "example", Domain: "mail.example.com", Name: "example-prod-mail"}.Credential(deployment())
	key.Requires = []string{domain.ID}

	reg := credspec.NewRegistry(key)
	reg.Prerequisites = []credspec.Prerequisite{domain}
	if err := reg.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}

	if key.Kind != credspec.KindAPIToken || key.Issuer.Type != credspec.IssuerResend || key.Generation.Method != credspec.MethodIssued {
		t.Errorf("issuer's part: %+v %+v %+v", key.Kind, key.Issuer, key.Generation)
	}
	if !strings.Contains(key.Generation.Steps[0], "example-prod-mail") || !strings.Contains(key.Entitlements[0].Resource, "mail.example.com") {
		t.Errorf("key's name and domain: %v %v", key.Generation.Steps, key.Entitlements)
	}
	if key.Sensitivity != credspec.SensitivityHigh || key.Rotation.Policy != credspec.PolicyOnDemand || key.Description == "" {
		t.Errorf("defaults: %v %+v %q", key.Sensitivity, key.Rotation, key.Description)
	}
	if key.ID != deployment().ID || key.Stores[0].Path != deployment().Stores[0].Path || key.Consumers[0].Via != "env SMTP_PASSWORD" {
		t.Errorf("deployment's part changed: %+v", key)
	}
	if domain.Name != "Resend sending domain" || domain.Issuer.Console != catalog.ResendDomainsConsole || !strings.Contains(domain.Done, "mail.example.com") {
		t.Errorf("domain: %+v", domain)
	}
}

// A field the deployment sets that the entry only defaults is kept.
func TestResendKeepsSetFields(t *testing.T) {
	c := deployment()
	c.Description = "Mails sign-in codes."
	c.Sensitivity = credspec.SensitivityCritical
	c.Rotation = credspec.Rotation{Policy: credspec.PolicyScheduled, IntervalDays: 90}
	key := catalog.ResendKey{Account: "example", Domain: "mail.example.com", Name: "k"}.Credential(c)
	if key.Description != c.Description || key.Sensitivity != c.Sensitivity || key.Rotation.IntervalDays != 90 {
		t.Errorf("set fields: %+v", key)
	}
	p := catalog.ResendDomain{Domain: "mail.example.com"}.Prerequisite(credspec.Prerequisite{Name: "Mail domain", Description: "Ours."})
	if p.Name != "Mail domain" || p.Description != "Ours." {
		t.Errorf("set fields: %+v", p)
	}
}
