package ldap

import (
	"github.com/go-ldap/ldap/v3"
	"github.com/google/uuid"
)

type GroupInfo struct {
	GroupID           uuid.UUID
	Name              string
	DisplayName       string
	Description       string
	DistinguishedName string
}

func (s *Service) searchGroups(l *ldap.Conn) ([]GroupInfo, error) {
	pageSize := s.cfg.BatchSize
	if s.cfg.MaxPageSize > 0 && pageSize > s.cfg.MaxPageSize {
		pageSize = s.cfg.MaxPageSize
	}

	return collectSearchPages(
		l,
		s.cfg.GroupBaseDN,
		s.cfg.GroupFilter,
		uniqueAttributes(append(
			groupSearchAttributes,
			s.cfg.GroupIDAttribute,
			s.cfg.GroupDisplayNameAttribute,
		)...),
		uint32(pageSize), //nolint // page size
		func(entry *ldap.Entry) (GroupInfo, bool, error) {
			group, err := groupInfoFromEntry(entry, s.cfg)
			if err != nil {
				return GroupInfo{}, false, nil
			}

			return group, true, nil
		},
	)
}

func (s *Service) searchGroup(l *ldap.Conn, groupID uuid.UUID) (GroupInfoWithMembers, error) {
	filter := groupIDFilter(s.cfg, groupID)
	req := ldap.NewSearchRequest(
		s.cfg.GroupBaseDN,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		1,
		0,
		false,
		filter,
		uniqueAttributes(append(
			groupSearchAttributes,
			s.cfg.GroupIDAttribute,
			s.cfg.GroupDisplayNameAttribute,
			"member",
		)...),
		nil,
	)

	res, err := l.Search(req)
	if err != nil {
		return GroupInfoWithMembers{}, err
	}
	if len(res.Entries) == 0 {
		return GroupInfoWithMembers{}, ErrGroupNotFound
	}

	users, err := s.searchUsers(l)
	if err != nil {
		return GroupInfoWithMembers{}, err
	}

	return groupWithMembersFromEntry(res.Entries[0], s.cfg, usersByDN(users))
}

func (s *Service) searchGroupsWithMembers(l *ldap.Conn) ([]GroupInfoWithMembers, error) {
	pageSize := s.cfg.BatchSize
	if s.cfg.MaxPageSize > 0 && pageSize > s.cfg.MaxPageSize {
		pageSize = s.cfg.MaxPageSize
	}

	users, err := s.searchUsers(l)
	if err != nil {
		return nil, err
	}

	byDN := usersByDN(users)

	return collectSearchPages(
		l,
		s.cfg.GroupBaseDN,
		s.cfg.GroupFilter,
		uniqueAttributes(append(
			groupSearchAttributes,
			s.cfg.GroupIDAttribute,
			s.cfg.GroupDisplayNameAttribute,
			"member",
		)...),
		uint32(pageSize), //nolint // page size
		func(entry *ldap.Entry) (GroupInfoWithMembers, bool, error) {
			group, err := groupWithMembersFromEntry(entry, s.cfg, byDN)
			if err != nil {
				return GroupInfoWithMembers{}, false, nil
			}

			return group, true, nil
		},
	)
}
