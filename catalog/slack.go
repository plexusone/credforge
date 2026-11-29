package catalog

import "github.com/plexusone/systemspec-credential/credspec"

// SlackAppsConsole is where a workspace's apps and their incoming webhooks
// are managed.
const SlackAppsConsole = "https://api.slack.com/apps"

// SlackWebhook is a Slack incoming webhook: a URL that posts messages to
// one channel as an app, such as an alerts channel. It cannot read the
// channel. Give each sending system and stack its own webhook, so one can be
// removed without silencing the others.
type SlackWebhook struct {
	// Workspace names the Slack workspace, as Issuer.Account.
	Workspace string
	// Channel is the channel the webhook posts to, such as #alerts.
	Channel string
	// App is the Slack app the webhook belongs to, such as example-alerts.
	App string
}

// Credential returns c as this webhook. It sets Kind, Issuer, Generation,
// Entitlements, Exposure and Revocation, and Description, Sensitivity and
// Rotation when they are empty.
func (w SlackWebhook) Credential(c credspec.Credential) credspec.Credential {
	c.Kind = credspec.KindAPIToken
	c.Issuer = credspec.Issuer{Type: credspec.IssuerSlack, Account: w.Workspace, Console: SlackAppsConsole}
	c.Generation = credspec.Generation{
		Method: credspec.MethodIssued,
		Where:  "Slack, the app's Incoming Webhooks page",
		Steps: []string{
			"At " + SlackAppsConsole + ", open the app " + w.App + " in the " + w.Workspace + " workspace, or Create New App, From scratch, with that name.",
			"Features, Incoming Webhooks: turn on Activate Incoming Webhooks.",
			"Add New Webhook to Workspace, choose " + w.Channel + ", and allow it.",
			"Copy the webhook URL and install it straight from that page; anyone holding it can post to the channel.",
		},
	}
	c.Entitlements = []credspec.Entitlement{{Resource: "Slack channel " + w.Channel + " in " + w.Workspace, Access: "post messages as the app " + w.App}}
	c.Exposure = "Post messages to " + w.Channel + " as " + w.App + ", such as false alerts or phishing links, until the webhook is removed. It cannot read the channel."
	c.Revocation = "Remove the webhook on the app's Incoming Webhooks page, or remove the app; its posts fail at once."
	if c.Description == "" {
		c.Description = "Slack incoming webhook URL that posts to " + w.Channel + " in " + w.Workspace + " as the app " + w.App + "."
	}
	if c.Sensitivity == "" {
		c.Sensitivity = credspec.SensitivityMedium
	}
	if c.Rotation.Policy == "" {
		c.Rotation = credspec.Rotation{Policy: credspec.PolicyOnDemand,
			Procedure: "Add a new webhook for the channel, install it and deploy, then remove the old one.",
			Impact:    "None if the new webhook is deployed before the old one is removed."}
	}
	return c
}
