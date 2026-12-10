package client

import "testing"

func TestTLSConfigServerName(t *testing.T) {
	tests := []struct {
		name           string
		config         Config
		wantServerName string
		wantInsecure   bool
	}{
		{
			name: "defaults to LDAP host",
			config: Config{
				LDAPHost: "ldap.example.org",
			},
			wantServerName: "ldap.example.org",
		},
		{
			name: "uses configured TLS server name",
			config: Config{
				LDAPHost:      "localhost",
				TLSServerName: "ldap.example.org",
			},
			wantServerName: "ldap.example.org",
		},
		{
			name: "preserves insecure setting",
			config: Config{
				LDAPHost:      "localhost",
				TLSServerName: "ldap.example.org",
				TLSInsecure:   true,
			},
			wantServerName: "ldap.example.org",
			wantInsecure:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tlsConfig(&tt.config)
			if got.ServerName != tt.wantServerName {
				t.Errorf("ServerName = %q, want %q", got.ServerName, tt.wantServerName)
			}
			if got.InsecureSkipVerify != tt.wantInsecure {
				t.Errorf("InsecureSkipVerify = %t, want %t", got.InsecureSkipVerify, tt.wantInsecure)
			}
		})
	}
}
