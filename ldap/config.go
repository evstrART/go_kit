package ldap

import (
	"strings"
	"time"
)

const (
	defaultGroupFilter       = "(objectClass=group)"
	defaultUserFilter        = "(&(objectCategory=person)(objectClass=user))"
	defaultLoginFilter       = "(sAMAccountName={{username}})"
	defaultUsernameAttribute = "sAMAccountName"
	defaultEmailAttribute    = "mail"
	defaultDisplayNameAttr   = "displayName"
	defaultIDAttribute       = "objectGUID"
	defaultGroupDisplayName  = "cn"
	defaultGroupIDAttribute  = "objectGUID"
	defaultBatchSize         = 500
	defaultMaxPageSize       = 10000
)

type Config struct {
	URL             string
	BindDN          string
	BindCredentials string
	// SearchBase is a legacy alias for BaseDN.
	//
	// Deprecated: use BaseDN.
	SearchBase string

	// SearchFilter is a legacy alias for UserFilter and LoginFilter.
	//
	// Deprecated: use UserFilter/LoginFilter.
	SearchFilter string

	BaseDN      string
	GroupBaseDN string

	UserFilter  string
	GroupFilter string
	LoginFilter string

	UsernameAttribute    string
	EmailAttribute       string
	DisplayNameAttribute string
	IDAttribute          string

	GroupDisplayNameAttribute string
	GroupIDAttribute          string

	BatchSize   int
	MaxPageSize int

	ConnectionTimeout *time.Duration
	OperationTimeout  *time.Duration
}

func (c *Config) SetDefaults() {
	if c == nil {
		return
	}

	// Backward compatibility with legacy config fields.
	// If new fields are set explicitly, they have priority.
	if c.BaseDN == "" && c.SearchBase != "" {
		c.BaseDN = c.SearchBase
	}

	if c.SearchFilter != "" {
		if c.UserFilter == "" {
			// Legacy SearchFilter could be built for login using {{username}}.
			// For listing users we must avoid an unexpanded placeholder.
			c.UserFilter = strings.ReplaceAll(c.SearchFilter, "{{username}}", "*")
		}
		if c.LoginFilter == "" && strings.Contains(c.SearchFilter, "{{username}}") {
			// Keep placeholder in place so Authenticate can substitute it.
			c.LoginFilter = c.SearchFilter
		}
	}

	if c.GroupFilter == "" {
		c.GroupFilter = defaultGroupFilter
	}

	if c.UserFilter == "" {
		c.UserFilter = defaultUserFilter
	}

	if c.LoginFilter == "" {
		c.LoginFilter = defaultLoginFilter
	}

	if c.UsernameAttribute == "" {
		c.UsernameAttribute = defaultUsernameAttribute
	}

	if c.EmailAttribute == "" {
		c.EmailAttribute = defaultEmailAttribute
	}

	if c.DisplayNameAttribute == "" {
		c.DisplayNameAttribute = defaultDisplayNameAttr
	}

	if c.IDAttribute == "" {
		c.IDAttribute = defaultIDAttribute
	}

	if c.GroupDisplayNameAttribute == "" {
		c.GroupDisplayNameAttribute = defaultGroupDisplayName
	}

	if c.GroupIDAttribute == "" {
		c.GroupIDAttribute = defaultGroupIDAttribute
	}

	if c.BatchSize <= 0 {
		c.BatchSize = defaultBatchSize
	}

	if c.MaxPageSize <= 0 {
		c.MaxPageSize = defaultMaxPageSize
	}

	if c.GroupBaseDN == "" {
		c.GroupBaseDN = c.BaseDN
	}
}
