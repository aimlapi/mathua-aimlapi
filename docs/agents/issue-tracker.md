# Issue tracker

Mathua tracks bugs, feature requests and assessment-quality work in GitHub Issues at `mathua-com/mathua`.

## For agents

Fetch the issues named in a branch, commit messages or pull request using the GitHub CLI:

```bash
gh issue view <number>
gh issue view <number> --json title,body,labels,comments
```

List open issues with `gh issue list --state open --limit 50`.

These commands use the operator's existing `gh` authentication. Do not put tokens in the repository or in agent instructions.

## Linking work to issues

- Put `Fixes #<number>` in the commit message or pull request body when the change closes an issue.
- Put `Related to #<number>` for related work that does not close the issue.
- Mention issue numbers in branch names and pull request titles when that helps reviewers.

## Review workflow

When a review starts from a fixed point, read the commit messages in the range and fetch each referenced issue with `gh issue view`. Use the fetched issue as the specification for the review.
