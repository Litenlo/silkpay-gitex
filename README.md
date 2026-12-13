# SilkPay Personal · GITEX GLOBAL 2026

Six CodeGryphon agents worked on 41 tasks to build a retail banking prototype for the UAE. This repository brings together the working application, a narrated walkthrough and a replay of the build recorded in Gryphon Center.

[English](https://litenlo.github.io/silkpay-gitex/en/) · [العربية](https://litenlo.github.io/silkpay-gitex/ar/) · [Français](https://litenlo.github.io/silkpay-gitex/fr/)

[Try the bank](https://litenlo.github.io/silkpay-gitex/bank/) · [Watch the presentation](https://litenlo.github.io/silkpay-gitex/en/demo/) · [Replay the build](https://litenlo.github.io/silkpay-gitex/en/build/) · [Explore all 41 tasks](https://litenlo.github.io/silkpay-gitex/en/artifacts/#tasks)

The GitHub Pages demo runs the Go handlers and SQLite inside your browser. Use the commands below to run the HTTP server locally. Both versions use fictional accounts.

![SilkPay home screen with fictional AED balances](report/after-home-1440.png)

## Run the report and application

With Go 1.27.5 or later installed, run these commands from the repository root.

```sh
go mod download
go run .
```

Open [the report](http://127.0.0.1:8080/). The server embeds the web client, report, screenshots and narration. It needs no Center instance, model provider, API key or separate database service. The first build needs access to the Go modules or a populated module cache.

- **[Watch presentation](http://127.0.0.1:8080/en/demo/)** runs the actual banking application in an iframe. Follow Amina in English, Arabic and French, or select a single language. The full tour takes about six minutes. You can pause, mute or restart it. The highlights under **Inside SilkPay** take about a minute.
- **Try SilkPay** opens [the interactive bank](http://127.0.0.1:8080/bank/). Choose **Sign in as Amina** with the prefilled fictional account. Try a transfer for AED 125.50, open the receipt, then compare equipment plans and request a fixed-price offer. Use **Reset demo** to start over.
- **[Build replay](http://127.0.0.1:8080/en/build/)** shows the reconstructed board and timeline. Seek through the project or explore [the redesign](http://127.0.0.1:8080/en/artifacts/sp-41/) and [the final rehearsal](http://127.0.0.1:8080/en/artifacts/sp-40/). **How was this built?** links a bank screen to a related work item.
- **[Artifacts](http://127.0.0.1:8080/en/artifacts/)** collects [requirements](http://127.0.0.1:8080/en/artifacts/#requirements), [Pix designs](http://127.0.0.1:8080/en/artifacts/#design), [development files](http://127.0.0.1:8080/en/artifacts/#development) and [testing](http://127.0.0.1:8080/en/artifacts/#testing) in one place. Search the 1,279 files by task, title or filename, or download the [full ZIP](http://127.0.0.1:8080/documents.zip). The Testing view includes 36 final reviews and nine returns. Inspect the [release rehearsal](http://127.0.0.1:8080/en/artifacts/#file/SP-40/qa-b/qa-report.json) in three languages or compare [SP-32](http://127.0.0.1:8080/en/artifacts/#file/SP-32/qa-b/qa-report.json) with earlier findings.
- **[Results](http://127.0.0.1:8080/en/#results)** explains the time calculation and the [estimated value of the recorded usage](docs/experiment.md). The six chats used 18,536.58 glyphs, equivalent to about US$289.17 at the December 13, 2026 Pro package rate.
- **Language** switches the site between [English](http://127.0.0.1:8080/), [Arabic](http://127.0.0.1:8080/ar/) and [French](http://127.0.0.1:8080/fr/). The bank and the short tour open in the selected language. Task briefs, stage notes and evidence retain their recorded wording.
- **Source code** includes a ZIP download when an operator attaches a reviewed archive before startup.

Use invented data only. This educational prototype simulates transactions, financing and bank actions. It has no connection to real accounts, suppliers, card networks or payment rails. The artwork on the report is a concept illustration.

## Run with Docker

```sh
docker compose up --build
```

Compose publishes the report on the loopback interface at port 8080. The image contains the Go binary and embedded assets. Its default build omits the optional downloadable ZIP.

## Where to start in the code

| Area | Entry points |
| --- | --- |
| Public site and guest lifecycle | [report_pages.go](report_pages.go), [showcase.go](showcase.go), [visits.go](visits.go) |
| Sign-in and shared request handling | [sessions.go](sessions.go), [http_api.go](http_api.go) |
| Bank and demo data | [ui.js](ui.js), [storage.go](storage.go), [transfers.go](transfers.go), [murabaha_workflow.go](murabaha_workflow.go) |
| Build replay and documents | [site](site/), [site.js](report/site.js), [timing.js](report/timing.js), [library.js](report/library.js), [records.js](report/records.js) |
| Narrated tour | [presentation.js](report/presentation.js) controls the theatre. [player.js](report/player.js) drives the bank in the iframe. |

## Verify the build

```sh
go mod verify
go vet ./...
go test -count=1 ./...
```

Run `python tests/publication.py` with Python 3.11 or later to verify the article markup and links. After packaging, add `--source dist/silkpay.zip` to check the archive structure and integrity. See [operating the showcase](docs/operations.md) for deployment checks.

Go files follow `gofmt`. JavaScript and CSS use Prettier 3.5.0 with the repository configuration. With the optional tools installed, run the following checks from the repository root.

```sh
staticcheck ./...
govulncheck ./...
prettier --check "*.js" "*.css" "report/*.js" "report/*.css" "pages/*.js"
```

For the optional browser test, use Python 3.11 or later in a virtual environment. Leave the Go service running in another terminal.

```sh
python -m pip install -r tests/requirements.txt
python -m playwright install chromium
python tests/browser.py
python tests/browser.py --full
```

The default smoke test checks the replay, task search, library, Pix reader, language selection, a posted transfer, RTL, reset and the mobile highlights. Pass `--chrome` to use installed Chrome or `--url` to change the loopback port. The full test runs the three-language presentation in real time.

## What was measured

| Measurement | Recorded value |
| --- | ---: |
| Completed tasks | 41 |
| Participating agents | 6 |
| Recorded stage time, overlaps counted once | 17 h 39 min |
| Combined stage time across agents | 29 h 02 min |
| Returns for rework | 9 |
| Glyphs used | 18,536.58 |

A human operator helped restore the exhibition setup and verified and submitted the final QA result. Timing covers attempts ending in a submission or rework request. It excludes breaks between those attempts and can include waiting within them. The [methodology](docs/experiment.md) explains the figures and the limits of the replay.

## Repository map

- `main.go`, `showcase.go` and `sessions.go` start the application and isolate visitor data.
- The other Go files implement the ledger, transfers, equipment plans, agreements, servicing, notifications and SQLite migrations.
- `index.html`, `ui.js`, `*_views.js`, `localization.js` and `translations.js` implement the banking experience.
- `report/` contains the microsite, presentation player, 27 narration clips and [task history](report/history.json).
- [Project files](report/library/catalog.json) indexes the published materials. [Library notes](docs/library.md) explain the scope and the changes made for publication.
- [Operations](docs/operations.md) covers the visitor lifecycle and release packaging. [Asset notes](NOTICE.md) document provenance.

This is a distribution snapshot. Exhibition commit references identify the original builds and are independent of this repository’s history.

## License

The original SilkPay code is available under the [MIT license](LICENSE), copyright 2026 Kirill Ivanov. See [NOTICE.md](NOTICE.md) for exclusions covering project records, media, branding and third-party material.
