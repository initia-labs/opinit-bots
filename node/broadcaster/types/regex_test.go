package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseAccountSequenceMismatch(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected uint64
		got      uint64
		ok       bool
	}{
		{
			name:     "sdk sequence mismatch",
			input:    "account sequence mismatch, expected 504, got 113: incorrect account sequence",
			expected: 504,
			got:      113,
			ok:       true,
		},
		{
			name:     "initia queued-tx sequence mismatch",
			input:    "account sequence mismatch, expected 10, got 12; use extension option /initia.tx.v1.ExtensionOptionQueuedTx for queued tx: incorrect account sequence",
			expected: 10,
			got:      12,
			ok:       true,
		},
		{
			name:     "initia mempool stale nonce",
			input:    "tx nonce 113 is stale for sender init1h8gndur39peuq65azuewngrr55ujspd7ryg2nl (expected >= 504): incorrect account sequence",
			expected: 504,
			got:      113,
			ok:       true,
		},
		{
			name:  "unrelated error",
			input: "insufficient fees; got: 1uinit required: 2uinit: insufficient fee",
			ok:    false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expected, got, err := ParseAccountSequenceMismatch(tc.input)
			if !tc.ok {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.expected, expected)
			require.Equal(t, tc.got, got)
		})
	}
}
