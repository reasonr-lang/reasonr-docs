# 4. A new interface element

The catalog of primitives covers most screens. When a feature needs a block it does not have, here is how it is asked for and delivered.

1. **The product engineer declares the primitive** in the model: what it binds to, its settings, its events, with a `##` that says what it is for ([lesson 5.4](../5-interface/4-ordering-a-primitive.md)). A primitive for one context's type goes in that context's `primitives/` folder; a general one in `src/primitives/`.
2. **The screen uses it at once.** Until it is implemented, the automatic interface stands in its place: the feature can be built, tested and even released.
3. **The task goes to the UI developers** as an issue in the interface's repository: the declaration, the screen that uses it, a sketch or a reference if the look matters, and the tests that pass through it.
4. **The UI developer implements it** in the interface's repository: `catalogs/<design system>/<Primitive>.tsx`, typed by the types the model generates, with its own test `<Primitive>.test.tsx`. `reasonr-ui dev` shows it on the primitives page with values of the model's types; `reasonr-ui typecheck` refuses an implementation that does not match the declaration.
5. **Acceptance**: the product engineer runs the feature's tests through the apps (`reasonrd test --driver web`) with the new build, and looks at the screen.

## Who decides what

- The product engineer decides **what** the block shows and what the user can do with it.
- The UI developer decides **how** it looks and behaves on each platform, and may propose a better declaration.
- If the declaration changes, it changes in the model first; the build tells the UI developer what no longer fits.

## When not to ask for one

If an existing primitive with another setting does the job, use it: every new primitive is code someone maintains. Ask the UI developers first; they know the catalog.

Next: [an integration](5-integration.md).
