# SilkPay project artifacts

The [catalog](../report/library/catalog.json) indexes 1,279 files delivered with the 41 exhibition tasks in Gryphon Center. The review set includes early screens, rework and test failures. Use the task history to see which version came later.

| Material | Count |
| --- | ---: |
| Markdown documents, including requirements, acceptance criteria, design handoffs, build notes and test reports | 159 |
| Screenshots and image assets | 648 |
| Read-only Pix HTML exports | 6 |
| Structured reports, test evidence and recorded stage submissions | 386 |
| Test scripts displayed as text | 77 |
| CSV samples | 3 |

## Explore the collection

Open [Project artifacts](http://127.0.0.1:8080/en/artifacts/) with the server running. Select Requirements, Pix designs, Development or Testing to browse a single stage. Open the [task directory](http://127.0.0.1:8080/en/artifacts/#tasks) for a dedicated page per task. The language switcher keeps the same task open. Each page links to its files and prerequisite tasks. Select **Print** in an article to print the document or save a PDF from the browser. The report interface and task titles support English, Arabic and French. The original material may include text in several languages.

- [SP-01 requirements](../report/library/SP-01/requirements.md) describe the first customer journeys, synthetic fixture and acceptance criteria.
- [SP-31 design handoff](../report/library/SP-31/design-handoff.md) covers Arabic screens. The web reader pairs six Pix exports with their captured renders. The HTML uses system fonts. Use the PNG for the precise appearance during testing. The editable master requires project access in Gryphon.
- [SP-41 design handoff](../report/library/SP-41/design-handoff.md) explains the visual direction, source references and frame decisions.
- [SP-40 QA](../report/library/SP-40/qa-b/qa-report.json) records the release rehearsal and its limitations.

## Reading test results

The [Testing view](http://127.0.0.1:8080/#testing) lists 45 QA outcomes in Center, sorted by submission date in Dubai. Of the 41 tickets, 36 have a final QA report. Eight tickets went back for another pass, including two returns on SP-32. [All testing files](http://127.0.0.1:8080/#testing-files) includes all 50 report files, including five identical copies of returned reports. The archive test verifies that each excluded copy is byte-identical to its numbered handoff.

The browser charts count individual rows from each report. Across the 34 distinct JSON reports there are 196 browser observations. The 11 Markdown reports retain their original written verdicts and tables. A submitted review may contain partial, failed or unexecuted cases. The report retains individual outcomes, limitations and the operator’s role in the release rehearsal. These are historical results from the exhibition.

Evidence links stay within the corresponding task and review. For a numbered rework, the reader uses the numbered attachments. Thirteen additional references match files in the original reviewer folder whose recorded modification times fall within that exact assignment. The catalog identifies these by name in `originalEvidence`. The download retains the archived content.

Use the report reader to open evidence and return to the same section. **Print** includes nested observations. Expand **Source data** to inspect the distributed JSON or CSV. Original scripts appear as read-only code.

## Distribution format

Each catalog `id` is the logical path in a task. The `file` field points to the distributed copy under `report/library/`. The 648 image references share 503 unique PNGs by content. The [downloadable ZIP](http://127.0.0.1:8080/documents.zip) restores each task's original filenames and directory layout. Test scripts retain a `.txt` suffix. They describe the original environment and can depend on private fixtures.

The published snapshot omits machine logs, private browser profiles, local launch configuration, access credentials and the original private Pix routes. Some identifiers and paths use placeholders. Published HTML exports contain only the static presentation. Historical test findings apply to the build and fonts used at the exhibition.

The article reader consumes pre-rendered `.md.json` companions. The export escapes raw HTML, keeps verified internal links and permits selected public references. Scripts and structured evidence are displayed as text. Treat these assets as reviewed application source. When changing a document, check its public copy and companion, then run `go test ./...` and `python tests/browser.py` with the server running.
