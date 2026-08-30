package ldap

import (
	"errors"
	"net"

	"github.com/go-ldap/ldap/v3"
	"github.com/google/uuid"
)

type Service struct {
	cfg *Config
}

type UserInfo struct {
	UserID            uuid.UUID
	DisplayName       string
	Username          string
	Email             string
	DistinguishedName string
}

type GroupInfoWithMembers struct {
	GroupID           uuid.UUID
	Name              string
	DisplayName       string
	Description       string
	DistinguishedName string
	Members           []UserInfo
}

func New(cfg *Config) *Service {
	cfg.SetDefaults()

	return &Service{
		cfg: cfg,
	}
}

func (s *Service) SearchUsers() ([]UserInfo, error) {
	ldapConn, err := s.connect()
	if err != nil {
		return nil, err
	}
	defer ldapConn.Close() //nolint // force close

	return s.searchUsers(ldapConn)
}

func (s *Service) SearchGroups() ([]GroupInfo, error) {
	ldapConn, err := s.connect()
	if err != nil {
		return nil, err
	}
	defer ldapConn.Close() //nolint // force close

	return s.searchGroups(ldapConn)
}

func (s *Service) SearchGroupsWithMembers() ([]GroupInfoWithMembers, error) {
	ldapConn, err := s.connect()
	if err != nil {
		return nil, err
	}
	defer ldapConn.Close() //nolint // force close

	return s.searchGroupsWithMembers(ldapConn)
}

func (s *Service) GetGroup(id uuid.UUID) (GroupInfoWithMembers, error) {
	ldapConn, err := s.connect()
	if err != nil {
		return GroupInfoWithMembers{}, err
	}
	defer ldapConn.Close() //nolint // force close

	return s.searchGroup(ldapConn, id)
}

func (s *Service) Authenticate(username, password string) (UserInfo, error) {
	ldapConn, err := s.connect()
	if err != nil {
		return UserInfo{}, err
	}
	defer ldapConn.Close() //nolint // force close

	userInfo, userDN, err := s.searchUser(ldapConn, username)
	if err != nil {
		return UserInfo{}, err
	}

	err = ldapConn.Bind(userDN, password)
	if err != nil {
		var credErr *ldap.Error
		if errors.As(err, &credErr) && credErr.ResultCode == 49 {
			return UserInfo{}, ErrWrongCredentials
		}

		return UserInfo{}, err
	}

	return userInfo, nil
}

func (s *Service) connect() (*ldap.Conn, error) {
	var ldapConn *ldap.Conn
	var err error

	if s.cfg.ConnectionTimeout != nil {
		d := net.Dialer{
			Timeout: *s.cfg.ConnectionTimeout,
		}
		ldapConn, err = ldap.DialURL(s.cfg.URL, ldap.DialWithDialer(&d))
	} else {
		ldapConn, err = ldap.DialURL(s.cfg.URL)
	}

	if err != nil {
		return nil, err
	}

	if s.cfg.OperationTimeout != nil {
		ldapConn.SetTimeout(*s.cfg.OperationTimeout)
	}

	if s.cfg.BindCredentials == "" {
		err = ldapConn.UnauthenticatedBind(s.cfg.BindDN)
	} else {
		err = ldapConn.Bind(s.cfg.BindDN, s.cfg.BindCredentials)
	}

	if err != nil {
		ldapConn.Close() //nolint // force close

		return nil, err
	}

	return ldapConn, nil
}
