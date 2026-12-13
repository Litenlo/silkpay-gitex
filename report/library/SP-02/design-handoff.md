# SP-02 — SilkPay Personal design handoff

## Pix collection and design system

- SilkPay Personal Pix master (ref-5378ba1b)
- Components · Ink & Mint (ref-e02cb244)


The **SilkPay Personal** Pix master contains 21 editable frames in one file: Components, Home and Accounts, Transfers, Financing, and Agreement and Activity. The Center result links to the master and the eight acceptance references. Use SP-01 `requirements.md` for fixture and business acceptance; sample references and dates in Pix are editorial fixtures, never client-side defaults.

## Responsive layout and system

- At 390 CSS px, keep 24 px gutters, a single reading and keyboard order, and a normal scrolling document. On the 1440 px desktop canvas, use a centered grid with approximately 96–104 px side gutters. Emphasize balance, amount, or product art in the main column and put owned accounts or the authoritative disclosure in the companion column. Collapse before any amount, account name, or date clips. Do not lock the app to the artboard height.
- Core tokens: ink `#101619`, graphite `#1B2529`, raised `#263438`, text `#F2F6F4`, secondary `#B3C2C2`, action/success `#7DE7BD`, warning `#F7CD88`, and error `#FFA6A3`. Ink text on solid mint actions. Use Work Sans with a system sans fallback; apply tabular numerals for currency and dates. Standard body 16/24, metadata 14/20; 4, 8, 12, 16, 24, 32 and 48 px spacing. Focus: 2 px mint outline with 3 px offset; controls at least 48 px high. Design-system controls are editable, copyable specimens on Components, not synchronized component instances.
- Use semantic links for navigation, buttons for mutations and properly labeled form fields. Group disclosure rows semantically with the label and value; do not implement them as multiline strings. Use CSS or SVG chevrons, not font-dependent symbols. Reserve space for loading and errors. Allow up to 180 ms ease-out for nonessential transitions; under reduced motion, switch without movement.
- `work-laptop-kit.png` is original 1536 × 1024 artwork, placed separately at both financing widths. Keep the 3:2 crop and preserve visible laptop, charger and cable. Provide descriptive alt text when not already described by adjacent product copy.

## State and integration contract

| Area | Behavior and states |
| --- | --- |
| Sign-in and navigation | Use protected Go routes and application session, no credentials in pixels. Loading: keep label readable, prevent duplicate submit. Invalid: show generic error without account enumeration; focus the first relevant field or error summary. Show the demo-data notice and sign-out in the authenticated shell; clear protected UI when the session expires. |
| Home and accounts | The API owns available AED balance and owned account rows. On loading, reserve row space and expose a loading status; on fetch failure show “Couldn’t load accounts” and Retry, not an AED 0.00 placeholder. Empty activity on a fresh seed is legitimate. Account detail shows the selected account’s own debit/credit legs; on Home use a short recent list with links to persisted records. |
| Transfer | Source, destination (own or approved recipient) and amount are separate controls. Use decimal input, authoritative validation and associated inline messages for too many decimals, invalid destination and insufficient funds. Review quote before posting. Show fee and total debit; Edit preserves entries; Cancel posts nothing. Announce pending confirmation and do not send another mutation if pressed twice. After an uncertain response, resolve via the same idempotent attempt; do not show a receipt without an authoritative posted result. Render the saved reference and timestamp and link to Activity. |
| Equipment financing | Eligible/available: pick bank-owned Work Laptop Kit and review offer; unavailable: explain that it cannot be offered and omit acceptance. Draft: show acquisition cost, fixed profit, total sale price, fees/upfront, and all installments before explicit acceptance. Show start date and use the server’s UAE-calendar schedule, including end-of-month clamping. Expired quote: request a fresh review; never silently replace terms. Accepted: Active demo agreement, stable reference, exact saved terms; no deposit debit. This is a disclosed cost-plus sale, not a cash loan or a live approval. |
| Agreement and Activity | Distinguish sale price from a transfer debit. Activity uses server ordering and timestamps in Asia/Dubai. Include useful empty, loading and retry states. A posted row opens the exact saved record. Print the accepted agreement with dark text on a light page, readable reference/date, all fixed terms and each dated row; hide navigation/actions in print and avoid splitting the totals or an installment row. |

## Verification and scope

Visually inspected the current Home, transfer review, receipt and financing frames at 390 and 1440 px, plus the Components and updated transfer form and desktop sign-in previews. Pix reported font substitution for unmatched fonts. The frames use synthetic examples and prototype routes for representative transitions, not working forms. Go/SQLite implementation, browser comparisons, print output, keyboard/runtime checks, tested commit and visible walkthrough were not run in this designer stage. Development and QA should use the pinned references and SP-01 acceptance, with QA owning the walkthrough and evidence.
