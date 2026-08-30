package ldap

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/go-ldap/ldap/v3"
	"github.com/google/uuid"
)

const groupNameMaxLength = 128

var groupSearchAttributes = []string{
	"distinguishedName",
	"cn",
	"name",
	"description",
}

func parseID(entry *ldap.Entry, attribute string) (uuid.UUID, error) {
	if strings.EqualFold(attribute, "objectGUID") {
		raw := rawAttributeValueCaseInsensitive(entry, attribute)
		if len(raw) == 0 {
			return uuid.UUID{}, errors.New("empty objectGUID")
		}
		if len(raw) != 16 {
			return uuid.UUID{}, fmt.Errorf("unexpected objectGUID length: %d", len(raw))
		}

		return uuid.Parse(formatGUID(raw))
	}

	return uuid.Parse(entry.GetAttributeValue(attribute))
}

func rawAttributeValueCaseInsensitive(entry *ldap.Entry, attribute string) []byte {
	for _, a := range entry.Attributes {
		if strings.EqualFold(a.Name, attribute) && len(a.ByteValues) > 0 {
			return a.ByteValues[0]
		}
	}

	return nil
}

func uniqueAttributes(attributes ...string) []string {
	for i := range attributes {
		attributes[i] = strings.TrimSpace(attributes[i])
	}

	attributes = slices.DeleteFunc(attributes, func(attribute string) bool {
		return attribute == ""
	})

	seen := make(map[string]struct{}, len(attributes))
	attributes = slices.DeleteFunc(attributes, func(attribute string) bool {
		if _, ok := seen[attribute]; ok {
			return true
		}
		seen[attribute] = struct{}{}

		return false
	})

	return attributes
}

// formatGUID formats a encoded GUID into a string.
func formatGUID(b []byte) string {
	return fmt.Sprintf("%02x%02x%02x%02x-%02x%02x-%02x%02x-%02x%02x-%02x%02x%02x%02x%02x%02x",
		b[3], b[2], b[1], b[0], b[5], b[4], b[7], b[6],
		b[8], b[9], b[10], b[11], b[12], b[13], b[14], b[15])
}

func objectGUIDBytesFromUUID(id uuid.UUID) []byte {
	// AD objectGUID is a binary GUID with mixed-endian encoding:
	// Data1 (4), Data2 (2), Data3 (2) are little-endian; the rest is as-is.
	return []byte{
		id[3], id[2], id[1], id[0],
		id[5], id[4],
		id[7], id[6],
		id[8], id[9], id[10], id[11], id[12], id[13], id[14], id[15],
	}
}

func usersByDN(users []UserInfo) map[string]UserInfo {
	byDN := make(map[string]UserInfo, len(users))
	for i := range users {
		key := strings.ToLower(strings.TrimSpace(users[i].DistinguishedName))
		if key == "" {
			continue
		}
		byDN[key] = users[i]
	}

	return byDN
}

func groupWithMembersFromEntry(
	entry *ldap.Entry,
	cfg *Config,
	usersByDN map[string]UserInfo,
) (GroupInfoWithMembers, error) {
	group, err := groupInfoFromEntry(entry, cfg)
	if err != nil {
		return GroupInfoWithMembers{}, err
	}

	return GroupInfoWithMembers{
		GroupID:           group.GroupID,
		Name:              group.Name,
		DisplayName:       group.DisplayName,
		Description:       group.Description,
		DistinguishedName: group.DistinguishedName,
		Members:           membersFromEntry(entry, usersByDN),
	}, nil
}

func membersFromEntry(entry *ldap.Entry, usersByDN map[string]UserInfo) []UserInfo {
	memberDNS := entry.GetAttributeValues("member")
	members := make([]UserInfo, 0, len(memberDNS))
	for _, dn := range memberDNS {
		key := strings.ToLower(strings.TrimSpace(dn))
		if key == "" {
			continue
		}
		if u, ok := usersByDN[key]; ok {
			members = append(members, u)
		}
	}

	return members
}

func groupIDFilter(cfg *Config, groupID uuid.UUID) string {
	if strings.EqualFold(cfg.GroupIDAttribute, "objectGUID") {
		var b strings.Builder
		for _, v := range objectGUIDBytesFromUUID(groupID) {
			fmt.Fprintf(&b, "\\%02x", v)
		}

		return fmt.Sprintf("(&%s(%s=%s))", cfg.GroupFilter, cfg.GroupIDAttribute, b.String())
	}

	return fmt.Sprintf("(&%s(%s=%s))", cfg.GroupFilter, cfg.GroupIDAttribute, ldap.EscapeFilter(groupID.String()))
}

func groupInfoFromEntry(entry *ldap.Entry, cfg *Config) (GroupInfo, error) {
	groupID, err := parseID(entry, cfg.GroupIDAttribute)
	if err != nil {
		return GroupInfo{}, err
	}

	displayName := entry.GetAttributeValue(cfg.GroupDisplayNameAttribute)
	if displayName == "" {
		displayName = entry.GetAttributeValue("name")
	}

	group := GroupInfo{
		GroupID:           groupID,
		Name:              prepareGroupName(entry.GetAttributeValue("cn")),
		DisplayName:       displayName,
		Description:       entry.GetAttributeValue("description"),
		DistinguishedName: entry.DN,
	}

	return group, nil
}

func prepareGroupName(name string) string {
	name = strings.ToLower(name)
	name = strings.Join(strings.Fields(name), "_")

	return truncateUTF8ToBytes(name, groupNameMaxLength)
}

func truncateUTF8ToBytes(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}

	var b strings.Builder
	b.Grow(maxBytes)

	for _, r := range s {
		runeLen := utf8.RuneLen(r)
		if b.Len()+runeLen > maxBytes {
			break
		}

		b.WriteRune(r)
	}

	return b.String()
}

func collectSearchPages[T any](
	l *ldap.Conn,
	baseDN, filter string,
	attributes []string,
	batchSize uint32,
	parse func(entry *ldap.Entry) (T, bool, error),
) ([]T, error) {
	pagingControl := ldap.NewControlPaging(batchSize)

	var result []T

	for {
		searchRequest := ldap.NewSearchRequest(
			baseDN,
			ldap.ScopeWholeSubtree,
			ldap.NeverDerefAliases,
			0,
			0,
			false,
			filter,
			attributes,
			[]ldap.Control{pagingControl},
		)

		searchResult, err := l.Search(searchRequest)
		if err != nil {
			return nil, err
		}

		for _, entry := range searchResult.Entries {
			item, ok, err := parse(entry)
			if err != nil {
				return nil, err
			}

			if ok {
				result = append(result, item)
			}
		}

		pagingResult := ldap.FindControl(
			searchResult.Controls,
			ldap.ControlTypePaging,
		)
		if pagingResult == nil {
			break
		}

		pc, ok := pagingResult.(*ldap.ControlPaging)
		if !ok {
			return nil, fmt.Errorf("unexpected control type: %T", pagingResult)
		}

		if len(pc.Cookie) == 0 {
			break
		}

		pagingControl.SetCookie(pc.Cookie)
	}

	pagingControl.SetCookie([]byte{})

	return result, nil
}
