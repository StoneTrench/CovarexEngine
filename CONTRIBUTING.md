# Contributing

Feel free to contribute, but since I'm only one person it could take awhile to approve or respond to a PR.

## Fork and Pull-Request

1. Fork the repository to your GitHub account.
1. Clone your fork to your local machine.
1. Optionally you can create a feature branch locally.
1. Make your changes. Make sure to follow the project's coding standards.
1. Commit and push your changes to your fork's main branch.
1. Open a pull request (PR) against the main repository.
1. If your PR contains multiple commits or big changes, you should include extra information in the PR description covering the following:
- Problem: What was problem that was solved?
- Solution: What is the solution that was implemented?
- Open Issues: Which related issues does this PR address? Link them where applicable.

A detailed description is not required for a simple PR containing only minor changes.

## Commit messages

Ignoring the mess that the old commit history is, please stick to the [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/#specification) specification from this point forward.

The type of the commit is about the intention of the changes made.

Use the imperative mood in commit descriptions (add, remove, implement).

```ebnf
COMMIT_MESSAGE = TYPE, [ '(', SCOPE, ')' ], [ '!' ], ':', MESSAGE;
```

The `!` marker means that this is a breaking change.


### Types

| Type      | Description                                         |
|-----------|-----------------------------------------------------|
| `add`     | Add something new.                                  |
| `change`  | Modify something existing.                          |
| `remove`  | Remove something existing.                          |
| `fix`     | Fix something broken.                               |
| `improve` | Make something better without changing its purpose. |
| `docs`    | Any documentation changes.                          |
| `test`    | Any test-related changes.                           |
| `style`   | Formatting-only changes.                            |
| `revert`  | Undo a previous commit.                             |

```rs
add(engine): implement user authentication
add(engine): create reusable button component

change(engine): redesign dropdown behavior
change(engine): update form submission flow

remove(engine): unused validation logic
remove(engine): deprecated components

fix(engine): prevent duplicate form submissions
fix(engine): resolve incorrect date formatting

improve(engine): simplify component logic
improve(engine): optimize form validation

docs(engine): update installation instructions
docs(engine): add component usage examples

test(engine): add dropdown interaction tests
test(engine): fix user authentication tests

style(engine): format component files
style(engine): fix inconsistent indentation

revert(engine): add user authentication
revert(engine): redesign dropdown behavior
```

## Versioning

```bnf
<MAJOR>.<MINOR>.<PATCH>[-rc.<RELEASE_CANDIDATE>]
```

Example:
- Release candidate: `9.12.951-rc.3`
- Stable release: `9.12.951`

Patch does not increment for every release candidate, or the release for a single cycle.