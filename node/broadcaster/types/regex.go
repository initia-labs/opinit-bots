package types

import (
	"regexp"
	"strconv"

	"github.com/pkg/errors"
)

var AccountSeqRegex = regexp.MustCompile("account sequence mismatch, expected ([0-9]+), got ([0-9]+)")

// StaleNonceRegex matches the mempool rejection used by initia L1 (abcipp, v1.4+)
// for a tx whose sequence is below the sender's next expected nonce
var StaleNonceRegex = regexp.MustCompile(`nonce ([0-9]+) is stale for sender \S+ \(expected >= ([0-9]+)\)`)

// ParseAccountSequenceMismatch returns the expected and got sequences from
// either the SDK "account sequence mismatch" error or the initia mempool
// "nonce is stale" error.
func ParseAccountSequenceMismatch(str string) (uint64, uint64, error) {
	if strs := AccountSeqRegex.FindStringSubmatch(str); strs != nil {
		return parseExpectedGot(strs[1], strs[2])
	}
	if strs := StaleNonceRegex.FindStringSubmatch(str); strs != nil {
		return parseExpectedGot(strs[2], strs[1])
	}
	return 0, 0, errors.New("not matched")
}

func parseExpectedGot(expectedStr, gotStr string) (uint64, uint64, error) {
	expected, err := strconv.ParseUint(expectedStr, 10, 64)
	if err != nil {
		return 0, 0, err
	}
	got, err := strconv.ParseUint(gotStr, 10, 64)
	if err != nil {
		return 0, 0, err
	}
	return expected, got, nil
}
