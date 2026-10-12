---
schema: 1
id: 01M4Q6HW1642A7PGE1VRWBCHWP
type: fix
scope: team
title: "npm publish answers 404 when you are not logged in, even for a package that exists"
created: 2026-10-12T04:39:51Z
source: user
tainted: false
fingerprint: d2090785c66d9d80
superseded_by: 01M4Q6J8FHHAM85QKMPNXTRYH8
---
npm returns 404 Not Found on a PUT to a package your token cannot write, so the message says the package is not in the registry when it is. Check npm whoami first: it answers 401 when there is no login. The platform packages exist from 0.1.10 onwards.
