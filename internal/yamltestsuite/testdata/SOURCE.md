# Vendored YAML Test Suite

These fixtures are vendored from the **YAML Test Suite**:

- Upstream: https://github.com/yaml/yaml-test-suite
- Vendored revision: `6ad3d2c` on the `data` branch, "Regenerated data from main 45db50ae", 2022-01-17.
  This is one commit after the tag `data-2022-01-17`.
- License: MIT (see `LICENSE` in this directory)

## Layout

The `data` branch keeps each case in a directory named by its four-character ID, such as `229Q`, and links a
descriptive name to it under `name/`. This copy follows the links: each directory has the descriptive name, such as
`aliases-in-block-sequence`. A case with several documents has numbered subdirectories, such as
`leading-tabs-in-double-quoted/01`.

The copy keeps these files unmodified, and leaves out `===` (the case's title), `test.event` and `emit.yaml`:

- `in.yaml`, the document;
- `in.json`, the JSON the document loads to, when it has one;
- `out.yaml`, the document as an emitter writes it;
- `error`, present when a parser must reject the document;
- `lex.token`, in `spec-example-2-1-sequence-of-scalars` only.

## Updating

Check out the `data` branch, copy each `name/` link's target under the link's name with the files above, and update
the revision. Do not edit the fixtures in place.
