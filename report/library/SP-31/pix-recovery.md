# SP-31 · Resume Arabic RTL design in Pix

Continue in the existing SilkPay Personal Pix file. Open these newly pinned revisions instead of using the earlier failed screenshots as the current result.

- Accounts, 1440 px (ref-3c7b42a8) has 13 editable Arabic layers with the project font applied.
- Transfer validation, 390 px (ref-f102d0d4) has 13 editable Arabic layers with the project font applied. Verified in the actual Pix editor with a successful project-font response. See pix-arabic-editor-390.png for joined text, Arabic-Indic digits and the validation message.

Select the project font **Noto Sans Arabic** for Arabic text. Source strings, names and shapes remain editable. Hosted server-side Pix review PNGs currently render the new glyphs with broken joining and ordering. Use the actual Pix editor canvas or the native HTML export opened in Chrome to verify joining and bidirectional text. Use the Pix API or read_pix_design layout to verify editable layers. Report those as editor/export checks and distinguish the server-renderer issue.

Finish the missing RTL frame coverage and states described in requirements.md and design-handoff.md. Keep the 390/1440 px layout, AED token isolation, and the same Pix file. Use the saved requirements and attach real pinned revisions plus visually checked evidence before submitting. Use plain Unicode Arabic for all editable text.

For new frames use the Pix editor's project font control, or run the following project-scoped helper from the product root with the pinned URLs as separate arguments. The helper uses native Pix project operations to bind the installed font to Arabic text layers, returns new immutable links, and downloads the matching native HTML exports. This is safe to retry after an interrupted connection. It is only available to the active Designer stage of SP-31.

  & '[local file]' -B .local/pix-arabic-handoff.py '<pinned Pix frame URL>'

Both pinned revisions were also verified in the actual Pix editor and exported to HTML at their design dimensions. Chrome loaded the embedded Noto Sans Arabic font and showed joined live Arabic text at 390 and 1440 px. Use pix-arabic-html-390.png and pix-arabic-html-1440.png as the visual evidence for these two existing frames.
