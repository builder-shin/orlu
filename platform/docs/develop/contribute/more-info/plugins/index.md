---
title: "Plugins"
sidebar_position: 10
---

Orlu plugins are isolated pieces of code written in Go and/or React. They're separate from the main repositories and are used to extend the functionality of the Orlu server and webapp.

- The Go portions run directly on the Orlu server, and are managed by the server at runtime.
- The React portions run in each user's browser, allowing developers to modify the user interface in [several ways](/developers/integrate/plugins/components/webapp/best-practices).

The plugin Help Wanted tickets are located in each plugin's respective GitHub repository. In order to browse all of the open tickets, see the plugin [Help Wanted tickets](https://mattermost.com/pl/help-wanted-plugins/) page with links to specific plugin repositories, as well as queries for Help Wanted tickets in all repositories. The [All Plugins Up for Grabs](https://github.com/issues?utf8=%E2%9C%93&q=repo%3Aorlu%2Forlu-plugin-agenda+repo%3Aorlu%2Forlu-plugin-antivirus+repo%3Aorlu%2Forlu-plugin-autolink+repo%3Aorlu%2Forlu-plugin-aws-SNS+repo%3Aorlu%2Forlu-plugin-custom-attributes+repo%3Aorlu%2Forlu-oembed-plugin+repo%3Aorlu%2Forlu-plugin-giphy+repo%3Aorlu%2Forlu-plugin-github+repo%3Aorlu%2Forlu-plugin-gitlab+repo%3Aorlu%2Forlu-plugin-google-calendar+repo%3Aorlu%2Forlu-plugin-jenkins+repo%3Aorlu%2Forlu-plugin-jira+repo%3Aorlu%2Forlu-plugin-msoffice+repo%3Aorlu%2Forlu-plugin-solar-lottery+repo%3Aorlu%2Forlu-plugin-suggestions+repo%3Aorlu%2Forlu-plugin-todo+repo%3Aorlu%2Forlu-plugin-webex+repo%3Aorlu%2Forlu-plugin-welcomebot+repo%3Aorlu%2Forlu-plugin-zoom+repo%3Aorlu%2Forlu-plugin-msteams-meetings+is%3Aopen+is%3Aissue+archived%3Afalse+label%3A%22help%20wanted%22%20label%3A%22up%20for%20grabs%22%20) link is useful to browse all repositories at once.

The plugin [developer setup](/developers/integrate/plugins/developer-setup) and [developer workflow](/developers/integrate/plugins/developer-workflow) pages are useful to learn about the plugin development environment. You can find more information about plugins in general [here](/developers/integrate/plugins).


<Note title="Note">
The `make` commands listed in the [developer workflow](/developers/integrate/plugins/developer-workflow#common-make-commands-for-working-with-plugins) page (specifically `make test` and `make check-style`) should be used locally to run certain tests before submitting a PR. This makes the PR review process much more streamlined overall.
</Note>

