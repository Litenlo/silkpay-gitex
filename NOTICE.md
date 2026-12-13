# Asset provenance

- Plus Jakarta Sans is bundled with its [SIL Open Font License](report/fonts/OFL.txt).
- The CodeGryphon name and gryphon icon identify the exhibition team.
- The SilkPay photography and laptop artwork come from the exhibition project. The purple card illustration was generated for the report. The screenshots show the synthetic application in the SP-41 design review.
- The WAV clips were rendered from the captions in [show.json](report/show.json) with Piper voices `en_US-amy-medium`, `ar_JO-kareem-medium` and `fr_FR-siwis-medium`. The models and synthesis runtime are separate from this distribution.
- The [project library](docs/library.md) contains exhibition deliverables and historical QA evidence. Six static Pix exports omit private project URLs, scripts and embedded font programs. The original renders are available as screenshots. External design references are credited in the respective handoff documents.
- The dependency list and checksums are in [go.mod](go.mod) and [go.sum](go.sum).

## Scope of the MIT license

The [MIT license](LICENSE) covers the original SilkPay source code, tests and build scripts by Kirill Ivanov. It excludes the exhibition records and documents, Pix designs, screenshots, photographs, illustrations, voice recordings, logos, names and other branding. Publication of those materials for viewing does not grant permission to reuse them under MIT.

Third-party software, fonts and other third-party materials retain their own terms. The static browser distribution includes the Go runtime support script and sql.js 1.17.0, with their respective license notices in `runtime/Go-LICENSE.txt` and `runtime/sql.js-LICENSE.txt`.
