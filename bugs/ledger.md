# Ledger

Every bug found in Guigui by this fork, and its state. The states and
what each one means are in hardening/bugs-and-reproductions. A test,
`ledger_test.go`, reads the table below and holds the directories and
the reproductions to it.

- **State** is `reproduced`, `filed`, `accepted`, `solved` or
  `rejected`.
- **Shows as** says in a word or two what a user would see.
- **Class** is `bug` when a reasonable app can hit it. It is
  `robustness` when only misuse or an unusual argument triggers it, but
  the library should fail clearly or tolerate it, and today does
  neither.
- **Reach** is `every app`, `some apps` or `contrived`: how likely an
  app is to meet it.
- **Signature** is text that the failing run of the reproduction
  prints. A run that exits with a failure status and prints it means
  the bug is still there. A run that exits with success means it is
  gone.
- **Form** is `program` when the reproduction is a program with a
  `main.go`, run from its own directory. It is `test` and a package
  directory when the code cannot be reached from outside its package:
  the reproduction is then a test file that the ledger test lays over
  that package without writing to it, and whose tests start with
  `TestRepro`.
- **Needs** is `display` when the reproduction opens a window, and `-`
  when it does not.
- **Upstream issue** is the link, once the maintainer has filed it.
- **Note** holds the reason for a rejection, or the commit that solved
  the bug.

| Name | State | Shows as | Class | Reach | Signature | Form | Needs | Upstream issue | Note |
|---|---|---|---|---|---|---|---|---|---|
| clipboard_write_erased_without_backend | reproduced | wrong result | bug | some apps | got "", want "copied" | program | - | - | - |
| create_monochrome_image_bounds_origin | reproduced | wrong result | bug | some apps | got 0 opaque pixels, want 16 | program | - | - | - |
| font_family_empty_no_fallback_panic | reproduced | panic | robustness | contrived | text: no faces are given at NewMultiFace | program | display | - | - |
| form_measure_trailing_hidden_item_zero | reproduced | wrong result | bug | some apps | got (0,0), want | program | display | - | - |
| linear_layout_measure_flexible_zero | reproduced | panic | robustness | some apps | integer divide by zero | program | - | - | - |
| linear_layout_measure_nested_exponential | reproduced | cost | bug | some apps | got 65536 calls, want at most 32 | program | - | - | - |
| list_id_index_out_of_range | reproduced | panic | robustness | some apps | index out of range [-1] | program | - | - | - |
| piece_table_find_line_bounds_empty_piece | reproduced | panic | bug | some apps | index out of range [-1] | program | display | - | - |
| piece_table_redo_selection_past_end | reproduced | wrong result | bug | some apps | got selection [0, 6] for a text of 3 bytes | test basicwidget/internal/piecetable | - | - | - |
| popup_cancelled_open_stays_in_open_popups | reproduced | wrong result | bug | some apps | got tooltip shown, want tooltip suppressed | program | display | - | - |
| set_opacity_nan_rebuilds_every_tick | reproduced | cost | robustness | contrived | got 240 builds in 60 idle ticks after SetOpacity(NaN) | program | display | - | - |
| set_scroll_offset_ignored_when_tps_below_ten | reproduced | wrong result | bug | some apps | got offset Y 0, want -100 | program | display | - | - |
| slider_draw_tick_per_step_hang | reproduced | hang | bug | some apps | hang: the frame after Slider.SetStep(1) did not finish within 1s | program | display | - | - |
| text_line_count_stale_after_set_then_replace | reproduced | wrong result | bug | some apps | got 1 lines, want 3 | program | - | - | - |
| text_prev_word_start_hangs_on_invalid_utf8 | reproduced | hang | bug | some apps | hang: Ctrl+Left in a line with invalid UTF-8 did not return within 5 seconds | program | display | - | - |
| text_single_line_replace_line_break_shifts_range | reproduced | wrong result | bug | some apps | got "012345678a b9", want "0123456789a b" | program | - | - | - |
| toggle_draw_panic_tps_below_twelve | reproduced | panic | bug | some apps | width at NewImage must be positive | program | display | - | - |
