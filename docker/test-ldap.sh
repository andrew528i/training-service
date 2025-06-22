#!/bin/bash

echo "Testing LDAP connection and searching for users..."
echo

# Test LDAP connection
echo "1. Testing LDAP connection:"
ldapsearch -x -H ldap://localhost:389 -D "cn=admin,dc=antiphishing,dc=local" -w admin123 -b "dc=antiphishing,dc=local" "(objectClass=*)" -s base
echo

# Search all users
echo "2. Searching all users:"
ldapsearch -x -H ldap://localhost:389 -D "cn=admin,dc=antiphishing,dc=local" -w admin123 -b "ou=users,dc=antiphishing,dc=local" "(objectClass=inetOrgPerson)"
echo

# Test specific user search
echo "3. Testing search for 'john':"
ldapsearch -x -H ldap://localhost:389 -D "cn=admin,dc=antiphishing,dc=local" -w admin123 -b "ou=users,dc=antiphishing,dc=local" "(cn=*john*)"
echo

# Test authentication
echo "4. Testing authentication for testuser:"
ldapwhoami -x -H ldap://localhost:389 -D "cn=testuser,ou=users,dc=antiphishing,dc=local" -w testpass123
echo

echo "LDAP test completed!" 