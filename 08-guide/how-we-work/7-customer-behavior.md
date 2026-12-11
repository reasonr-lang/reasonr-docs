# 7. A customer's special behavior

A customer, one clinic of the chain or one client of the service, wants the system to behave differently for them.

1. **Is it a setting?** If every customer may want it, it is a field or a feature of the base: a deposit percentage each clinic sets is data, not an extension.
2. **Is it an agreed difference?** If the base already has a **rule** for it, an extension replaces the rule ([lesson 7.3](../7-growing/3-extensions.md)).
3. **Is it new?** The product engineer adds a rule to the base at the point where customers may differ, with the base's behavior as its default; then the customer's extension replaces it.
4. **The extension's tests** check the customer's behavior; base tests it breaks on purpose are excluded by name, with the reason, and the reviewer reads every exclusion.
5. **The platform engineers** set the customer's tenant to run the model with the extension.

## Never a copy

A customer never gets a copy of the model. A copy works for a month; then a fix made in the base does not reach it, and the two drift apart for good. An extension is small, adds only, and runs every base test.

Next: [partners and the API](8-partners-api.md).
