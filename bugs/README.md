# Bugs

<!-- bugs -->

The bugs this fork has found in Guigui and that upstream has not
solved. Each one has a directory here, with a page that is the issue
text ready to file, and the smallest program that shows the bug against
plain upstream. None of them is fixed in the fork: a fix comes from
upstream with a sync (hardening/bugs-and-reproductions).

This page is written by a program from [`ledger.md`](ledger.md) and the
title of each bug's page. To change it, change those and run
`go run ./internal/hardening/bugspage` from the root of the repository.
A test fails when they disagree.

## Reading one

Open the bug's page. It says what happens, what should happen, why it
happens with file and line, and the strongest reason someone could give
that it is not a bug, with the answer. The program on the page is the
same, byte for byte, as the one in the bug's `repro/` directory.

## Running one

A reproduction depends only on upstream Guigui, at the commit the bug
was found at. It exits with a failure status and prints its signature
when the bug shows, and exits with success when the bug is gone.

In Fish, from the bug's directory:

```fish
cd repro; and go run .
```

One that needs a display opens a window when run on a desktop. On a
machine without a desktop it runs under a virtual display:

```fish
cd repro; and env GUIGUI_COLOR_MODE=dark xvfb-run -a -s "-screen 0 1280x1024x24" go run .
```

A reproduction that is a test names its package on its page, with the
command that lays the test over that package.

To run all of them against the fork's tree as it stands, from the root
of the repository:

```fish
env GUIGUI_COLOR_MODE=dark xvfb-run -a -s "-screen 0 1280x1024x24" go test ./bugs/
```

That test passes only when every bug below still reproduces.

## Order

Within each class the bugs are ordered by what a user would see, the
worst first: a panic, a hang, a wrong result, a cost. Each line gives
that, the title of the bug's page, how likely an app is to meet the
bug, its state in the ledger, and whether its reproduction needs a
display.

[The leads](leads.md) are the places that look wrong and have not been
shown to be. [The ledger](ledger.md) holds every bug with its state and
signature.

## Bugs

A reasonable app can meet each of these. 13 of them.

- **panic**: [PieceTable.FindLineBounds panics in a focused TextInput once text follows a ReadValueFrom that read nothing](piece_table_find_line_bounds_empty_piece/README.md) (some apps, reproduced, needs a display)
- **panic**: [Toggle.Draw panics when the TPS is below 12 or is SyncWithFPS](toggle_draw_panic_tps_below_twelve/README.md) (some apps, reproduced, needs a display)
- **hang**: [Slider.Draw strokes one tick per step value, so a wide range with a small step freezes the app](slider_draw_tick_per_step_hang/README.md) (some apps, reproduced, needs a display)
- **hang**: [Text.prevWordStart never returns when the caret is in a line with invalid UTF-8, so Ctrl+Left freezes the app](text_prev_word_start_hangs_on_invalid_utf8/README.md) (some apps, reproduced, needs a display)
- **wrong result**: [clipboard.Read forgets what clipboard.Write stored when no clipboard backend is available](clipboard_write_erased_without_backend/README.md) (some apps, reproduced)
- **wrong result**: [CreateMonochromeImage returns a blank or shifted image when the source bounds do not start at (0, 0)](create_monochrome_image_bounds_origin/README.md) (some apps, reproduced)
- **wrong result**: [Form.Measure returns (0,0) when the last item is hidden and the fixed width is below the natural width](form_measure_trailing_hidden_item_zero/README.md) (some apps, reproduced, needs a display)
- **wrong result**: [PieceTable.Redo returns a selection past the end of the text after merged IME edits made the text shorter](piece_table_redo_selection_past_end/README.md) (some apps, reproduced, a test in `basicwidget/internal/piecetable`)
- **wrong result**: [A Popup opened and closed within one tick stays in openPopups, and its next SetOpen(true) no longer suppresses a tooltip](popup_cancelled_open_stays_in_open_popups/README.md) (some apps, reproduced, needs a display)
- **wrong result**: [Panel.SetScrollOffset does nothing when the TPS is below 10 or is SyncWithFPS](set_scroll_offset_ignored_when_tps_below_ten/README.md) (some apps, reproduced, needs a display)
- **wrong result**: [Text.LineCount keeps a stale line count after ForceSetValue then ReplaceValueAtSelection](text_line_count_stale_after_set_then_replace/README.md) (some apps, reproduced)
- **wrong result**: [Text.ReplaceValueAtSelection inserts at the wrong offset in a single-line text when the inserted text has a multi-byte line break](text_single_line_replace_line_break_shifts_range/README.md) (some apps, reproduced)
- **cost**: [LinearLayout.Measure measures each default-size item twice, so the calls to a leaf's Measure double with every same-direction nesting level](linear_layout_measure_nested_exponential/README.md) (some apps, reproduced)

## Robustness

Only misuse or an unusual argument triggers each of these, but the library should then fail clearly or tolerate it, and today does neither. 4 of them.

- **panic**: [LinearLayout.Measure divides by zero for an item with FlexibleSize(0)](linear_layout_measure_flexible_zero/README.md) (some apps, reproduced)
- **panic**: [List.ID panics for an index that ItemByIndex and its other siblings accept](list_id_index_out_of_range/README.md) (some apps, reproduced)
- **panic**: [A Text with an empty FontFamily and DisableFallback panics in resolveFace when it is drawn](font_family_empty_no_fallback_panic/README.md) (contrived, reproduced, needs a display)
- **cost**: [Context.SetOpacity with NaN makes the app rebuild the widget tree four times per tick, forever](set_opacity_nan_rebuilds_every_tick/README.md) (contrived, reproduced, needs a display)
