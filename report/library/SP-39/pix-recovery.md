# SP-39 · Arabic RTL recovery in Pix

Resume the existing comparison design in the SilkPay Pix master. The Arabic mobile draft has an updated pinned revision with the project's Noto Sans Arabic font applied to all 15 editable Arabic layers. The text source and the pinned English and French versions are preserved. Verified Arabic mobile revision (ref-00645a49)

The native Pix HTML export of that revision was opened in Chrome at 390 px. The project font loaded and the live Arabic objects were present. The frame shows the joined heading, Arabic instalment digits, stable AED values, and the full Save draft label. The page had no horizontal overflow. Use compare-ar-390-verified.png for this revision. The hosted server-side raster uses a separate renderer and the older blocked image belongs to the superseded revision.

Review the new Arabic frame together with the already checked English and French frames in design-handoff.md. Update the handoff and result-designer.json with the current Arabic pinned revision and verified screenshot when you submit the design. Development will implement and test the live financing comparison.
