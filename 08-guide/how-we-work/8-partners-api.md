# 8. Partners and the API

Other companies' systems, insurers, partner clinics, a city's health portal, call the product's API. Their developers change their code rarely; the model changes daily.

1. **The product engineer publishes** what partners may call: `reasonr api publish 'Clinic.Appointment.BookFor'` ([lesson 6.5](../6-outside/5-api-for-partners.md)). Nothing is open to partners until published.
2. **A release of the API** is `reasonr api release`: the version of the day, frozen in `api/versions/`. The partner's developers get the OpenAPI of that version, `reasonr api openapi --version 2027-01-15`, and send `Reasonr-Version` in their calls.
3. **From then on, `reasonr check` guards the promise**: a change that would break a released version is an error, with the fix (`@was` for a rename, a default for a new parameter).
4. **Retiring something** is announced: `reasonr api deprecate ... --sunset <date>` puts the date in the API's answers; `reasonrd api usage` shows who still calls it; after the date it may go.

## Who decides what

- The product engineer decides what is published and when it is retired, with the customer.
- The platform engineers run the API: its addresses, limits and credentials for each partner.
- The partner decides when to move to a newer version, within the dates announced.

Next: [data in production](9-data-in-production.md).
