# Reading the experiment

## Scope

The team started with a backlog for a UAE personal banking demo. The analyst documented the journeys. The designer maintained a shared Pix file. Two developers worked on the Go, SQLite and browser layers. Two QA agents exercised the build and prepared walkthroughs. Roles checked Center on a three-minute schedule and claimed eligible work. Some tickets covered only a design, requirement or release check.

Center recorded 41 completed runs and 181 assignment windows. The published history contains 105 submitted stage results, nine requests for rework and 67 released assignments. It excludes canceled runs. A release of an assignment can reflect a timeout or interrupted work. It does not imply a failed test.

[SP-41](../report/history.json) included a new interface and Arabic right-to-left receipts. The team checked text in the application after the design preview had trouble shaping Arabic. The exhibition build used for the last rehearsal was `381dbff2c3dc5e7a0ddb1a6e7efec5121f4a1e22`. The distribution adds a standalone report server, per-visitor isolation, presentation controls and links to the build history.

## Evidence and interpretation

The [history file](../report/history.json) contains the task briefs, dependency keys, stage summaries, timestamps, role names and final verification list. The original task identifiers and local build hashes are retained for traceability. The SP-12 rework note has been translated into English. Stage notes describe the build at that point in time. Later work can supersede an earlier result.

Timestamps are Unix milliseconds. The [stage clock](../report/timing.js) keeps the 105 submissions and nine returns for rework. A stage runs from the claim to the recorded outcome. The 67 releases without a result stay in the ticket history. Some releases were registered the next day after the stand reopened. We exclude these intervals because the records cannot distinguish time spent on an interrupted attempt from time away.

The union of the 114 recorded intervals covers 17 h 39 min. Overlapping intervals for the same agent count once in that agent’s total. Adding the six totals gives 29 h 02 min. The figures exclude breaks between stages, may include waiting within a stage and may omit work saved before a reclaim. They measure recorded stage time only. Values are truncated to whole minutes after summing.

The replay uses that same time axis. Each card shows the role on a recorded stage or the queue for its next handoff. The timeline displays only intervals with an outcome. Even pacing gives each transition equal playback time, including brief resubmissions. Turning it off advances in proportion to the recorded duration. Both modes skip periods outside those intervals.

A glyph is CodeGryphon’s usage unit. The value comes from the six participating chats. The report rounds the headline to the nearest whole glyph and shows the total to two decimal places. The [international CodeGryphon catalog](https://codegryphon.ai/api/ext/payments/catalog) listed the Pro package at US$39 for 2,500 glyphs on December 13, 2026. Applying that rate to the unrounded total gives 18,536.580049 × US$39 ÷ 2,500 ≈ US$289.17. This estimates the value of the glyphs consumed. The records contain no purchase history or individual task costs.

The browser controls drive the actual UI using the recorded selectors and synthetic fixture. Three languages each have eight scenes plus a workflow recap. New references and dates in a visitor’s session can differ from the original screenshots. The guided tour and hands-on bank use separate SQLite databases.
