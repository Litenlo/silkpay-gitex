# SP-35 Developer build report

- Local commit: `22fb2066090842c161f6f937ee78b9a028fc81f0`. Author and committer: Project author. No push. Tracked product files match HEAD; browser artifacts were untracked.
- The build passed after applying the repository ownership exception to the build process only. Live `/health` returned `ok` and the same SHA.
- The authenticated agreement detail provides the accepted offer version, previously settled fils and outstanding fils. The saved schedule and recorded settlements supply the installment itemization. There is no customer write, payment, fee or rebate.
- The integration test checked distinct version 2 totals: 440001 fils outstanding initially; 330000 after settling 110001; zero after all installments settled. It checked unauthenticated and foreign reads, POST rejection and unchanged settlement counts, balances and financial activity on repeated reads.
- Full Go tests, vet, module verification, JavaScript syntax and whitespace checks exited 0 (`checks.md`).
- Amina's authenticated browser showed AED 1,100.00 settled and AED 3,300.00 outstanding, plus one settled and three upcoming installments. Sign-in redirected to Home, so the initial assertion against the agreement failed; after opening the agreement while signed in, it rendered the expected values and read-only disclaimer. The fully settled case was covered by the Go integration test, not this browser smoke check.
- The live response and browser screenshot are attached. QA owns the demo walkthrough.
