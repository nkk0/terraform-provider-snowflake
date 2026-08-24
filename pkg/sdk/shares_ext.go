package sdk

import (
	"context"
	"strings"
)

func (v *Share) ExternalID() ExternalObjectIdentifier {
	return NewExternalObjectIdentifier(NewAccountIdentifierFromFullyQualifiedName(v.OwnerAccount), NewAccountObjectIdentifier(v.Name))
}

func (r shareRow) additionalConvert(s *Share) error {
	s.To = parseShareConsumerAccounts(r.To)
	return nil
}

// parseShareConsumerAccounts parses the comma-separated "to" column of SHOW SHARES.
// Entries are expected in the "<organization_name>.<account_name>" format, but entries
// in other formats (e.g. account locators) are kept as locator-style identifiers instead
// of failing; a single malformed entry must not drop the whole consumer list.
func parseShareConsumerAccounts(value string) []AccountIdentifier {
	entries := ParseCommaSeparatedStringArray(value, false)
	accounts := make([]AccountIdentifier, 0, len(entries))
	for _, entry := range entries {
		if entry == "" {
			continue
		}
		if id, err := ParseAccountIdentifier(entry); err == nil {
			accounts = append(accounts, id)
		} else {
			accounts = append(accounts, NewAccountIdentifierFromAccountLocator(entry))
		}
	}
	return accounts
}

func (r *shareDetailsRow) additionalConvert(s *ShareInfo) error {
	s.Kind = ObjectType(r.Kind)
	trimmedS := strings.Trim(r.Name, "\"")
	// TODO(SNOW-1229218): Use a common mapper to get object id.
	s.Name = s.Kind.GetObjectIdentifier(trimmedS)
	return nil
}

func (s *shares) DescribeProvider(ctx context.Context, id AccountObjectIdentifier) ([]ShareInfo, error) {
	return s.Describe(ctx, id)
}

func (s *shares) DescribeConsumer(ctx context.Context, id ExternalObjectIdentifier) ([]ShareInfo, error) {
	opts := &DescribeShareOptions{name: id}
	dbRows, err := validateAndQuery[shareDetailsRow](s.client, ctx, opts)
	if err != nil {
		return nil, err
	}
	return convertRows[shareDetailsRow, ShareInfo](dbRows)
}
