package client

import (
	"crypto/tls"
	"fmt"

	"github.com/go-ldap/ldap/v3"
)

func DialAndBind(c *Config) (*ldap.Conn, error) {
	conn, err := dial(c)
	if err != nil {
		return nil, err
	}

	// bind to current connection
	// Use UnauthenticatedBind for anonymous access when credentials are empty
	if c.BindUser == "" && c.BindPassword == "" {
		err = conn.UnauthenticatedBind("")
	} else {
		err = conn.Bind(c.BindUser, c.BindPassword)
	}
	if err != nil {
		conn.Close()
		return nil, err
	}

	// return the LDAP connection
	return conn, nil
}

func tlsConfig(c *Config) *tls.Config {
	serverName := c.TLSServerName
	if serverName == "" {
		serverName = c.LDAPHost
	}

	return &tls.Config{
		ServerName:         serverName,
		InsecureSkipVerify: c.TLSInsecure,
	}
}

func dial(c *Config) (*ldap.Conn, error) {
	uri := fmt.Sprintf("%s:%d", c.LDAPHost, c.LDAPPort)

	if c.TLS {
		return ldap.DialTLS("tcp", uri, tlsConfig(c))
	}

	conn, err := ldap.Dial("tcp", uri)
	if err != nil {
		return nil, err
	}

	if c.StartTLS {
		err = conn.StartTLS(&tls.Config{
			InsecureSkipVerify: true,
		})
		if err != nil {
			return nil, err
		}
	}
	return conn, err
}
