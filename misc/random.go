package misc

import (
	"bytes"
	"math/rand"
)

const (
	letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
)

// GenerateRandomString generates a string of n-length random charaters.
// Characters are limitted to alphabets or numbers so that genreated strings
// are acceptable by Shogi-server. Note that it should not be used for serious
// passwords as math/rand is used.
func GenerateRandomString(n int) string {
	var ret bytes.Buffer
	for i := 0; i < n; i++ {
		x := rand.Intn(len(letters))
		s := string(letters[x])
		ret.WriteString(s)
	}
	return ret.String()
}

/* vim: set ts=4 sw=4 ft=go : */
