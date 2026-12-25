---
title: "cherrypicker"
weight: 10
description: >
  
---

Cherrypicker is an external prow plugin that can also run as a standalone bot.
It automates cherry-picking merged PRs into different branches. Cherrypicks are
triggered from either comments or labels in GitHub PRs that need to be cherrypicked.

For comments:

```
/cherrypick release-1.10
```

The above comment will result in opening a new PR against the `release-1.10` branch
once the PR where the comment was made gets merged or is already merged.

To use label, you need to apply labels that contain the name of the branch in the form:

```
cherrypick/XXX
```

where XXX is the name of the branch.

The bot uses its own fork to push patches that need to be cherry-picked and opens
PRs out of those patches. The fork is created automatically by the bot so there is
no need to set it up manually.

Cherry-pick pull requests are opened with "allow edits from maintainers" when
GitHub accepts the request, so maintainers of the base repository can push to
the cherry-pick branch without extra permissions. Anyone else who needs to push
(for example to resolve conflicts) can comment `/cherry-pick-invite` on the
cherry-pick pull request to be invited as a collaborator of the bot's fork.

With the `hold` conflict policy, the bot opens a conflicted cherry-pick as a
draft at creation and adds the `do-not-merge/hold` label. This avoids automatic
Prow presubmits on known-conflicted commits. After resolving the conflicts, mark
the PR as Ready for review (or ask a maintainer to do so) to start normal CI,
and comment `/unhold`. Clean cherry-picks are opened ready for review as before;
manual test commands are unchanged.

Required scopes for the oauth token that need to be used are `read:org` and `repo`.
