// Package catalog describes credentials that services issue, so a registry
// lists them without restating what the service decides: what its console
// calls them, how one is made, what it may do, what a stolen one exposes
// and how it is revoked.
//
// A credential has two parts. The deployment's part is where it lives and
// who reads it: its ID, system, environment, status, stores and consumers.
// The issuer's part is the same for everyone who uses the service. Each
// entry here takes a credspec.Credential or credspec.Prerequisite carrying
// the deployment's part and returns it with the issuer's part filled in.
// The fields an entry fills are listed on it; it leaves every other field
// as given.
package catalog
