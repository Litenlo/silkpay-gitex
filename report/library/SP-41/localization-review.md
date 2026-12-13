# SP-41 · Localization review addendum

## French mobile transfer review

Open the pinned editable revision (ref-6a372886) in the existing SilkPay Personal master, page **Home and Accounts**. This is the fourteenth frame in the handoff. It retains the original mobile review hierarchy and the prototype’s edit/confirm destinations; those destinations remain English and do not exercise a real transfer.

Reviewed the exact saved Pix render at 390 × 844. The heading and button fit; the disclosure wraps over three lines; `125,50 AED` and the fee remain legible. Pix reported no overflow, clipping, text collisions, control alignment findings, or rendering limitations. [Saved render](transfer-review-fr-390.png). This is design evidence, not proof of locale behavior in the running app.

## Current receipt revisions

- Arabic receipt (390 px) (ref-8f97ebb2) | [Evidence](receipt-ar-390-native-layout.png)
- Arabic activity and receipt (1440 px) (ref-c0cf1d0f) | [Evidence](receipt-ar-1440-native-layout.png)
- French posted receipt (1440 px) (ref-6000032a) | [Evidence](receipt-fr-1440.png)

Native layout confirmed editable Arabic text at both widths, the Noto Sans Arabic project font, alignment, and AED, fee and reference tokens in separate layers. The raster captures are layout evidence only; they do not verify joining or bidi. The French desktop receipt renders without clipping or overlap. Actual Arabic joining, bidi, keyboard behavior, and fit in the Go/SQLite application remain for implementation QA.
