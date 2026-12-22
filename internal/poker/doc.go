// Package poker runs a single No-Limit Texas Hold'em hand, from the blinds to
// the settlement of every pot, and builds what each seat is allowed to see.
//
// The package is pure: it does not import network, database, clock, logging,
// randomness or os. The deck comes in as a parameter, so the same deck and the
// same actions always produce the same hand. purity_test.go enforces this
// for this package and its subpackages card and eval.
package poker
