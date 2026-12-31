// Package assertion issues the identity assertion an application can verify
// on every request: a short-lived JWS, signed by this edge with Ed25519, that
// names the person the edge just authorized for that application.
//
// The identity headers (X-Auth-Request-*) are only as trustworthy as the hop
// between the edge and the application. An assertion is not: an application
// that pins this edge's public key accepts it from any hop, and rejects a
// forged, replayed or expired one. Routes opt in with identity_assertion.
//
// Claims and Check are the pure core; Signer and the key file are the shell.
// The shared wire contract and verifier live in productkit/assertion.
package assertion

import (
	"crypto/ed25519"
	"time"

	shared "github.com/octaviosantacruz/productkit/ozalassertion"
)

// Header carries the assertion to the application. The trust stage strips
// any client-supplied copy, in every spelling.
const Header = shared.Header

// Lifetime bounds how long an assertion is accepted. It covers one request,
// with room for clock skew, and nothing more.
const Lifetime = shared.Lifetime

// Claims is what the edge asserts. JSON names follow RFC 7519.
type Claims = shared.Claims

// Person is the authorized identity the claims describe.
type Person = shared.Person

// Build returns the claims for one request. It never asserts an anonymous
// visitor: an empty subject is an error.
func Build(issuer, audience string, p Person, now time.Time, id string) (Claims, error) {
	return shared.Build(issuer, audience, p, now, id)
}

// Rejection codes are stable for tests, logs and metrics.
const (
	RejectMalformed = shared.RejectMalformed
	RejectAlgorithm = shared.RejectAlgorithm
	RejectKey       = shared.RejectKey
	RejectSignature = shared.RejectSignature
	RejectIssuer    = shared.RejectIssuer
	RejectAudience  = shared.RejectAudience
	RejectExpired   = shared.RejectExpired
	RejectNotYet    = shared.RejectNotYet
	RejectLifetime  = shared.RejectLifetime
	RejectSubject   = shared.RejectSubject
	RejectID        = shared.RejectID
)

// Check applies the rules a verifier must apply after the signature: the
// expected issuer and audience, a subject and an ID, the validity window with
// at most skew of clock difference, and a lifetime no longer than Lifetime.
// It returns "" when the claims are acceptable, or a rejection code.
func Check(c Claims, issuer, audience string, now time.Time, skew time.Duration) string {
	return shared.Check(c, issuer, audience, now, skew)
}

// KeyID names a public key.
func KeyID(public ed25519.PublicKey) string {
	return shared.KeyID(public)
}

// ParsePublicKeyPEM reads a pinned public key.
func ParsePublicKeyPEM(data []byte) (ed25519.PublicKey, error) {
	return shared.ParsePublicKeyPEM(data)
}
