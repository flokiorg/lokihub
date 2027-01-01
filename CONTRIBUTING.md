# Contributing

## Sending a change

1. Fork [flokiorg/lokihub](https://github.com/flokiorg/lokihub) on GitHub, make your change on a branch, and open a pull request.
2. A member brings it to Flokicoin's own git server, where we review and merge. Your commits keep your name.
3. Within three days your pull request gets one answer, and it is closed with it:
   - **It's in**, with a link to the commit. GitHub's copy of `main` shows it soon after.
   - **It isn't**, with the reason and what would change that. To try again, open a new pull request.

GitHub shows your pull request as closed, not merged, even when your change is in: the merge happens on our server.
We can't write comments on GitHub, so please don't wait for questions there. Say in the pull request what the change does
and why.

Found a bug you can't fix yourself? Use the [bug report form](https://github.com/flokiorg/lokihub/issues/new/choose). We read every report and
fix what we can, but we can't answer there. Never post your seed or keys.

Found a security hole? Write to security@flokicoin.org, never here.

Have an idea for something new? Send it as a [FEP](https://github.com/flokiorg/feps#the-fep-process). Our community is on
Nostr, and [the way in opens soon](https://docs.flokicoin.org/join).

Members bring a pull request over as [feps describes](https://github.com/flokiorg/feps/blob/main/CONTRIBUTING.md#for-members-bringing-a-pull-request-over),
with this repository's name in place of `feps`.

## Releasing (for members)

A merge to `main` that changes `VERSION`, `CHANGELOG.md` or `.github/workflows/release.yaml` releases the version in
`VERSION`, once CI's checks pass in the same run. Nobody has to start anything on GitHub.

- A stable version (`0.5.1`) gets the Linux server and the Linux, Windows and macOS desktop apps. An rc (`0.6.0-rc.1`) gets
  the Linux server alone. If one of them can't be built, nothing is published.
- The top heading of `CHANGELOG.md` names the version, without `-rc.N`. Its section becomes the release's notes.
- Nothing is released while that heading is `## [Unreleased]`, or once the version has its tag. To collect changes without
  releasing them, keep `## [Unreleased]` on top.
