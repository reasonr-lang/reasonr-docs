# 9. Data in production

The model changes, and the data stored by the old model stays. Most changes need nothing; a few need a migration, and a migration is part of the release.

1. **The product engineer changes the model.** The engine itself handles new fields, renames with `@was`, new indexes, new event parameters with defaults, fields becoming `@sensitive` ([lesson 7.5](../7-growing/5-changing-production.md)).
2. **When it cannot**, the compiler says so, and the product engineer writes a **migration** in the language: it goes through the records and calls their commands, so the rules and the history hold.
3. **The migration is tested** like everything else: on a copy of the data in a preview environment, and with the tests of the commands it calls.
4. **The platform engineers run it** with the release: `reasonrd migrate` shows what it will do, then does it, before the new model serves requests. A unique index that finds duplicates stops the migration with their list; the business decides which record wins.

## Sensitive data

A request to forget a person is a command (`forget`), not a migration. After restoring a backup, the platform engineers repeat the forgets made since the backup (`reasonrd sensitive replay --since <time>`), so a restore never brings a forgotten person back.

Next: [a bug](10-bugs.md).
