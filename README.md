# Terraform LDAP

## Installation

You can easily install the latest version with the following:

```shell
go get -u github.com/elastic-infra/terraform-provider-ldap
```

Then add the plugin to your local `.terraformrc`:

```shell
cat >> ~/.terraformrc <<EOF
providers {
  ldap = "${GOPATH}/bin/terraform-provider-ldap"
}
EOF
```

## Provider example

```hcl
provider "ldap" {
  ldap_host     = "ldap.example.org"
  ldap_port     = 389
  bind_user     = "cn=admin,dc=example,dc=com"
  bind_password = "admin"
}
```

## Resource LDAP Object example

```hcl
resource "ldap_object" "foo" {
  # DN must be complete (no RDN!)
  dn = "uid=foo,dc=example,dc=com"

  # classes are specified as an array
  object_classes = [
    "inetOrgPerson",
    "posixAccount",
  ]

  # attributes are specified as a set of 1-element maps
  attributes = [
    { sn              = "10" },
    { cn              = "bar" },
    { uidNumber       = "1234" },
    { gidNumber       = "1234" },
    { homeDirectory   = "/home/billy" },
    { loginShell      = "/bin/bash" },
    # when an attribute has multiple values, it must be specified multiple times
    { mail            = "billy@example.com" },
    { mail            = "admin@example.com" },
  ]
}
```

The Bind User must have write access for resource creation to succeed.

### LDAPS through a local tunnel

When connecting through a local port-forward, use `tls_server_name` to verify the
certificate against the LDAP server's DNS name while connecting to `localhost`:

```hcl
provider "ldap" {
  ldap_host        = "localhost"
  ldap_port        = 1636
  tls              = true
  tls_server_name  = "ldap.example.org"
}
```

For LDAPS, certificate verification remains enabled by default. The
`tls_server_name` setting controls both TLS SNI and the certificate hostname
check; when omitted, it defaults to `ldap_host`. It can also be set with the
`LDAP_TLS_SERVER_NAME` environment variable. `tls_insecure = true` disables
certificate verification.

## Features

This provider is feature complete.
As of the latest release, it supports resource creation, reading, update, deletion
and importing.
It can be used to create nested resources at all levels of the hierarchy, 
provided the proper (implicit or explicit) dependencies are declared.
When updating an object, the plugin computes the minimum set of attributes that 
need to be added, modified and removed and surgically operates on the remote 
object to bring it up to date.
When importing existing LDAP objects into the Terraform state, the plugin can
automatically generate a .tf file with the relevant information, so that the 
following ```terraform apply``` does not drop the imported resource out of the
remote LDAP server due to it missing in the local ```.tf``` files.
In order to have the plugin generate this file, put the name of the output file
(which must *not* exist on disk) in the ```TF_LDAP_IMPORTER_PATH``` environment 
variable, like this:
```shell
$> export TF_LDAP_IMPORTER_PATH=a123456.tf 
$> terraform import ldap_object.a123456 uid=a123456,ou=users,dc=example,dc=com
```
and the plugin will create the ```a123456.tf``` file with the proper information.
Then merge this file into your existing ```.tf``` file(s).

## Limitations

The provider supports LDAPS (`tls`) and StartTLS (`start_tls`). For LDAPS,
certificate verification is enabled by default; `tls_server_name` overrides the
hostname used for SNI and certificate verification, and defaults to
`ldap_host`. Setting `tls_insecure = true` disables certificate verification.
The StartTLS connection currently skips certificate verification. LDAP
connections use TCP only; UDP is not supported.
