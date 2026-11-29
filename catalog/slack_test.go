package catalog_test

import (
	"strings"
	"testing"

	"github.com/plexusone/systemspec-credential/credspec"

	"github.com/plexusone/credforge/catalog"
)

func TestSlackWebhook(t *testing.T) {
	hook := catalog.SlackWebhook{Workspace: "example", Channel: "#alerts", App: "example-alerts"}.Credential(deployment())
	if err := credspec.NewRegistry(hook).Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if hook.Kind != credspec.KindAPIToken || hook.Issuer.Type != credspec.IssuerSlack || hook.Issuer.Account != "example" ||
		hook.Issuer.Console != catalog.SlackAppsConsole || hook.Generation.Method != credspec.MethodIssued {
		t.Errorf("issuer's part: %+v %+v %+v", hook.Kind, hook.Issuer, hook.Generation)
	}
	steps := strings.Join(hook.Generation.Steps, " ")
	for _, want := range []string{"example-alerts", "#alerts", "Incoming Webhooks"} {
		if !strings.Contains(steps, want) {
			t.Errorf("steps lack %q: %v", want, hook.Generation.Steps)
		}
	}
	if !strings.Contains(hook.Entitlements[0].Resource, "#alerts") || !strings.Contains(hook.Exposure, "cannot read") || hook.Revocation == "" {
		t.Errorf("entitlement, exposure, revocation: %+v %q %q", hook.Entitlements, hook.Exposure, hook.Revocation)
	}
	if hook.Sensitivity != credspec.SensitivityMedium || hook.Rotation.Policy != credspec.PolicyOnDemand || hook.Description == "" {
		t.Errorf("defaults: %v %+v %q", hook.Sensitivity, hook.Rotation, hook.Description)
	}
	if hook.ID != deployment().ID || hook.Stores[0].Path != deployment().Stores[0].Path || hook.Consumers[0].Via != "env SMTP_PASSWORD" {
		t.Errorf("deployment's part changed: %+v", hook)
	}
}

// A field the deployment sets that the entry only defaults is kept.
func TestSlackWebhookKeepsSetFields(t *testing.T) {
	c := deployment()
	c.Description = "Alerts when sign-in mail halts."
	c.Sensitivity = credspec.SensitivityHigh
	c.Rotation = credspec.Rotation{Policy: credspec.PolicyScheduled, IntervalDays: 365}
	hook := catalog.SlackWebhook{Workspace: "example", Channel: "#alerts", App: "a"}.Credential(c)
	if hook.Description != c.Description || hook.Sensitivity != c.Sensitivity || hook.Rotation.IntervalDays != 365 {
		t.Errorf("set fields: %+v", hook)
	}
}
