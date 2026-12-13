# Reading the experiment

## Scope

The team started with a backlog for a UAE personal banking demo. The analyst documented the journeys. The designer maintained a shared Pix file. Two developers worked on the Go, SQLite and browser layers. Two QA agents exercised the build and prepared walkthroughs. Roles checked Center on a three-minute schedule and claimed eligible work. Some tickets covered only a design, requirement or release check.

Center recorded 41 completed runs and 181 assignment windows. The published history contains 105 submitted stage results, nine requests for rework and 67 released assignments. It excludes canceled runs. A release of an assignment can reflect a timeout or interrupted work. It does not imply a failed test.

[SP-41](../report/history.json) included a new interface and Arabic right-to-left receipts. The team checked text in the application after the design preview had trouble shaping Arabic. The exhibition build used for the last rehearsal was `381dbff2c3dc5e7a0ddb1a6e7efec5121f4a1e22`. The distribution adds a standalone report server, per-visitor isolation, presentation controls and links to the build history.

## Evidence and interpretation

The [history file](../report/history.json) contains the task briefs, dependency keys, stage summaries, timestamps, role names and final verification list. The original task identifiers and local build hashes are retained for traceability. The SP-12 rework note has been translated into English. Stage notes describe the build at that point in time. Later work can supersede an earlier result.

Timestamps are Unix milliseconds. The assignment clock starts at a claim and ends when the work is submitted, returned or released. Center merges overlapping windows for each agent before summing their time. Some long assignments include inactive time when the exhibition was idle. Elapsed time covers the first recorded claim through the last completed run, including overnight gaps.

The board reconstructs state from recorded windows. A task appears when its run was created. It starts in the backlog, moves to the agent’s column while assigned and waits in the next recorded role’s column between assignments. Only the recorded completion moves it to Done. The timeline displays the original window lengths. When **Speed through quiet periods** is checked, the player caps the playback weight of each gap between events at three minutes of project time. The visible clock always shows the original elapsed time.

A glyph is CodeGryphon’s usage unit. The value comes from the six participating chats. The report rounds the headline to the nearest whole glyph and shows the total to two decimal places. It assigns no currency amount or individual cost to tasks.

The browser controls drive the actual UI using the recorded selectors and synthetic fixture. Three languages each have eight scenes plus a workflow recap. New references and dates in a visitor’s session can differ from the original screenshots. The guided tour and hands-on bank use separate SQLite databases.
