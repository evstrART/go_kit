package ldap

import (
	"strings"

	"github.com/go-ldap/ldap/v3"
)

func (s *Service) searchUsers(l *ldap.Conn) ([]UserInfo, error) {
	pageSize := s.cfg.BatchSize
	if s.cfg.MaxPageSize > 0 && pageSize > s.cfg.MaxPageSize {
		pageSize = s.cfg.MaxPageSize
	}

	return collectSearchPages(
		l,
		s.cfg.BaseDN,
		s.cfg.UserFilter,
		uniqueAttributes(
			s.cfg.IDAttribute,
			s.cfg.EmailAttribute,
			s.cfg.UsernameAttribute,
			s.cfg.DisplayNameAttribute,
		),
		uint32(pageSize), //nolint // page size
		func(entry *ldap.Entry) (UserInfo, bool, error) {
			userID, err := parseID(entry, s.cfg.IDAttribute)
			if err != nil {
				return UserInfo{}, false, nil
			}

			return UserInfo{
				UserID:            userID,
				Email:             entry.GetAttributeValue(s.cfg.EmailAttribute),
				Username:          entry.GetAttributeValue(s.cfg.UsernameAttribute),
				DisplayName:       entry.GetAttributeValue(s.cfg.DisplayNameAttribute),
				DistinguishedName: entry.DN,
			}, true, nil
		},
	)
}

func (s *Service) searchUser(
	l *ldap.Conn,
	username string,
) (userInfo UserInfo, userDN string, err error) {
	sf := strings.ReplaceAll(s.cfg.LoginFilter, "{{username}}", ldap.EscapeFilter(username))
	sreq := ldap.NewSearchRequest(
		s.cfg.BaseDN,
		ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, 0, false,
		sf,
		uniqueAttributes(
			s.cfg.IDAttribute,
			s.cfg.EmailAttribute,
			s.cfg.UsernameAttribute,
			s.cfg.DisplayNameAttribute,
		),
		nil,
	)

	sres, err := l.Search(sreq)
	if err != nil {
		return UserInfo{}, "", err
	}

	if len(sres.Entries) != 1 {
		return UserInfo{}, "", ErrUserNotFound
	}

	entry := sres.Entries[0]

	userID, err := parseID(entry, s.cfg.IDAttribute)
	if err != nil {
		return UserInfo{}, "", err
	}

	return UserInfo{
		UserID:            userID,
		Username:          entry.GetAttributeValue(s.cfg.UsernameAttribute),
		Email:             entry.GetAttributeValue(s.cfg.EmailAttribute),
		DisplayName:       entry.GetAttributeValue(s.cfg.DisplayNameAttribute),
		DistinguishedName: entry.DN,
	}, entry.DN, nil
}
