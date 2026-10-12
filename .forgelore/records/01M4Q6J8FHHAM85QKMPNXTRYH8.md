---
schema: 1
id: 01M4Q6J8FHHAM85QKMPNXTRYH8
type: fix
scope: team
title: "npm publish answers 404 when you are not logged in, even for a package that exists"
created: 2026-10-12T04:40:04Z
source: user
tainted: false
fingerprint: d2090785c66d9d80
---
npm returns 404 Not Found on a PUT to a package the token cannot write, so the message reads 'is not in this registry' about a package that is. Check npm whoami first: with no login it answers 401 Unauthorized, which is the honest error. The platform packages have existed since 0.1.10, so a 404 naming one of them is about the token and never about the name.
