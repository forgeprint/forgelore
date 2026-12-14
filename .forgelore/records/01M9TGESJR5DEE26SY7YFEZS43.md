---
schema: 1
id: 01M9TGESJR5DEE26SY7YFEZS43
type: decision
scope: team
title: "The Claude directory accepts command hooks only from Verified organizations, and Verified needs a DNS-proven domain"
created: 2026-12-14T14:49:08Z
source: user
tainted: false
---
The developer portal's Validate blocks any plugin whose hooks/hooks.json has command hooks unless the submitting organization is Verified; changing the hook type does not help. Verified is requested under Help and appeals and needs a paid plan, a domain proven with a DNS TXT record, and a person at Anthropic matching the legal name and website to that domain. A github.io site cannot be proven. Until then Forgelore's plugin is installed from its own marketplace: /plugin install forgelore --marketplace forgeprint/forgeprint.
