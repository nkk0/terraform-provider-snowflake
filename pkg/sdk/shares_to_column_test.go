package sdk

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShares_ParseShareConsumerAccounts(t *testing.T) {
	testCases := []struct {
		name     string
		to       string
		expected []AccountIdentifier
	}{
		{
			name:     "empty",
			to:       "",
			expected: []AccountIdentifier{},
		},
		{
			name: "single account",
			to:   "MY_ORG.CONSUMER1",
			expected: []AccountIdentifier{
				NewAccountIdentifier("MY_ORG", "CONSUMER1"),
			},
		},
		{
			name: "multiple accounts",
			to:   "MY_ORG.CONSUMER1, MY_ORG.CONSUMER2",
			expected: []AccountIdentifier{
				NewAccountIdentifier("MY_ORG", "CONSUMER1"),
				NewAccountIdentifier("MY_ORG", "CONSUMER2"),
			},
		},
		{
			name: "trailing separator does not drop the list",
			to:   "MY_ORG.CONSUMER1, MY_ORG.CONSUMER2, ",
			expected: []AccountIdentifier{
				NewAccountIdentifier("MY_ORG", "CONSUMER1"),
				NewAccountIdentifier("MY_ORG", "CONSUMER2"),
			},
		},
		{
			name: "account locator entry is kept",
			to:   "MY_ORG.CONSUMER1, ABC12345",
			expected: []AccountIdentifier{
				NewAccountIdentifier("MY_ORG", "CONSUMER1"),
				NewAccountIdentifierFromAccountLocator("ABC12345"),
			},
		},
		{
			name: "only account locators",
			to:   "ABC12345, DEF67890",
			expected: []AccountIdentifier{
				NewAccountIdentifierFromAccountLocator("ABC12345"),
				NewAccountIdentifierFromAccountLocator("DEF67890"),
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, parseShareConsumerAccounts(tc.to))
		})
	}
}

func TestShares_ShareRowConvertTo(t *testing.T) {
	row := shareRow{
		Kind:         "OUTBOUND",
		OwnerAccount: "MY_ORG.MY_ACCOUNT",
		Name:         "MY_SHARE",
		DatabaseName: "MY_DATABASE",
		To:           "MY_ORG.CONSUMER1, ABC12345, MY_ORG.CONSUMER2",
	}

	share, err := row.convert()
	require.NoError(t, err)

	assert.Equal(t, []AccountIdentifier{
		NewAccountIdentifier("MY_ORG", "CONSUMER1"),
		NewAccountIdentifierFromAccountLocator("ABC12345"),
		NewAccountIdentifier("MY_ORG", "CONSUMER2"),
	}, share.To)
}
