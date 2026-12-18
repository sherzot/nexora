# R1 owner-admin CLI

`r1-admin init SETTINGS LOCALE` explicitly initializes fresh R1 custody only.
`r1-admin open SETTINGS GENERATION LOCALE` records a current scoped opening for
that exact fresh generation. Locales: uz, en, ja, ru. No UID-derived admin grant,
automatic reopen, store repair, reset or cleanup is offered. UNKNOWN is distinct
from DENIED and must be investigated without repeating a dispatch.

Settings/credentials remain in canonical owner-private paths outside Git. The
kernel peer/account observation is not a human Approval or executable attestation.

`r1-admin verify-tls SETTINGS LOCALE` performs only the pinned loopback
PostgreSQL TLS handshake and returns the observed leaf SHA-256. Bootstrap compares
it with the retained exact certificate; this command neither authenticates to SQL
nor changes policy, sessions, certificates or database data.
