package cmd

import (
	curl "github.com/Ullaakut/go-curl"
)

// Curler is an interface that mirrors the CURL interface of the go-curl library.
// Used for mocking.
type Curler interface {
	Setopt(opt int, param any) error
	Perform() error
	Getinfo(info curl.CurlInfo) (any, error)
	Duphandle() Curler
}

// Curl wraps go-curl's *CURL to satisfy the Curler interface.
type Curl struct {
	*curl.CURL
}

// Compile-time check that *Curl implements Curler.
var _ Curler = (*Curl)(nil)

// Duphandle wraps (*curl.CURL).Duphandle, returning a Curler.
// Returns nil if the receiver or underlying handle is nil.
func (c *Curl) Duphandle() Curler {
	if c == nil || c.CURL == nil {
		return nil
	}
	return &Curl{c.CURL.Duphandle()}
}