package catalog

import "github.com/plexusone/systemspec-credential/credspec"

// Resend's consoles.
const (
	ResendKeysConsole    = "https://resend.com/api-keys"
	ResendDomainsConsole = "https://resend.com/domains"
)

// Resend's SMTP service, where an API key is the password.
const (
	ResendSMTPHost = "smtp.resend.com"
	ResendSMTPUser = "resend"
)

// ResendKey is a Resend API key with sending access to one domain: the
// least a key that only sends mail needs. Give each sending system its own
// key, so one can be revoked without stopping the others' mail.
type ResendKey struct {
	// Account names the Resend account, as Issuer.Account.
	Account string
	// Domain is the verified domain the key may send from, such as
	// mail.example.com.
	Domain string
	// Name is the key's name in Resend, such as example-prod-mail.
	Name string
}

// Credential returns c as this key. It sets Kind, Issuer, Generation,
// Entitlements, Exposure and Revocation, and Description, Sensitivity and
// Rotation when they are empty.
func (k ResendKey) Credential(c credspec.Credential) credspec.Credential {
	c.Kind = credspec.KindAPIToken
	c.Issuer = credspec.Issuer{Type: credspec.IssuerResend, Account: k.Account, Console: ResendKeysConsole}
	c.Generation = credspec.Generation{
		Method: credspec.MethodIssued,
		Where:  "Resend dashboard, API Keys",
		Steps: []string{
			"In Resend, API Keys, Create API key: name it " + k.Name + ", permission Sending access, domain " + k.Domain + ".",
			"Install it straight from Resend's page; it is shown once.",
		},
	}
	c.Entitlements = []credspec.Entitlement{{Resource: "Resend, domain " + k.Domain, Access: "sending access: send mail from the domain"}}
	c.Exposure = "Send mail as " + k.Domain + ", such as a convincing phishing message, until the key is revoked, and use the account's sending quota."
	c.Revocation = "Delete the key in Resend, API Keys; its mail stops at once."
	if c.Description == "" {
		c.Description = "Resend API key with sending access to " + k.Domain + " only. Over SMTP it is the password at " + ResendSMTPHost + ", with the user " + ResendSMTPUser + "."
	}
	if c.Sensitivity == "" {
		c.Sensitivity = credspec.SensitivityHigh
	}
	if c.Rotation.Policy == "" {
		c.Rotation = credspec.Rotation{Policy: credspec.PolicyOnDemand,
			Procedure: "Create a new key in Resend, install it and deploy, then delete the old key.",
			Impact:    "None if the new key is deployed before the old one is deleted."}
	}
	return c
}

// ResendDomain is a Resend account's verified sending domain, which its
// keys send from. A subdomain such as mail.example.com keeps the mail's
// reputation and DMARC policy apart from the main domain's, and leaves the
// main domain's own mail records untouched.
type ResendDomain struct {
	// Account names the Resend account, as Issuer.Account.
	Account string
	// Domain is the sending domain.
	Domain string
}

// Prerequisite returns p as this domain's setup. It sets Issuer, Steps and
// Done, and Name and Description when they are empty.
func (d ResendDomain) Prerequisite(p credspec.Prerequisite) credspec.Prerequisite {
	p.Issuer = credspec.Issuer{Type: credspec.IssuerResend, Account: d.Account, Console: ResendDomainsConsole}
	p.Steps = []string{
		"Create the Resend account, with two-factor authentication, if there is none.",
		"Domains, Add domain: " + d.Domain + ".",
		"Publish the DKIM and SPF records Resend shows in the domain's DNS zone, exactly as shown and not proxied.",
		"Once it verifies, publish _dmarc." + d.Domain + " TXT \"v=DMARC1; p=none\", unless a parent domain's DMARC record already covers it, and tighten it once mail is seen to pass.",
	}
	p.Done = "Resend lists " + d.Domain + " as Verified."
	if p.Name == "" {
		p.Name = "Resend sending domain"
	}
	if p.Description == "" {
		p.Description = d.Domain + ", verified in Resend, so its mail is signed with DKIM and passes SPF."
	}
	return p
}
