# Spike: scripted input

Run on 2026-12-01. What a spike is: [README](README.md).

## The question

Can Guigui, with its source untouched, be driven by scripted mouse,
keyboard and text input in a test, with the same frames on every run?

## The answer

Yes, and with no patch at all. Ebitengine v2.11.0-alpha, the version
upstream Guigui pins, ships `exp/vmhost`: a host program runs the app as
a headless guest, steps its ticks, injects input and reads frames back.

## What was tried

**A patched copy of Ebitengine (dropped).** A copy of v2.10.0-alpha.11,
the version this fork pins, got a hook where input enters
(`gameforui.go`), a fixed clock step and a frame readback: 98 lines in 3
files. It worked on the fork. Against upstream it failed twice. The
patch did not apply, because the clock was rewritten in v2.11. And typed
text never arrived, because on Linux v2.11 delivers text through the
input method path, not through the input state the hook writes.

**The official headless host (kept).** The app is built with the tag
`ebitenginevmguest` and started with `EBITENGINE_VM_ENDPOINT` set, so
its `RunGame` connects to a host instead of opening a window. The host
uses `vmhost.GuestSession`: `MoveCursor`, `PressMouseButton`, `PressKey`,
`AdvanceTicks`, `AdvanceFrame`, and `GuestTextInput.Commit` for text.
Ebitengine's own template is
`skills/run-ebitengine-app-headless/_driver/main.go`.

## What was measured

The app under test was a root widget with a `Button`, a `TextInput` and
a `Text`, on upstream Guigui `00a8a2c` with no changes. The script
clicked the button twice, clicked the text input, typed `abc` and
pressed Enter. The machine was a Linux container with 4 cores, software
rendering on a virtual display, and a 640 by 480 window in dark mode.

| Check | Result |
|---|---|
| Button events | 2 down, 2 up |
| Text input | `a`, `ab`, `abc`, then committed on Enter |
| Same frame digest on two runs, 180 ticks | yes |
| Same frame digest on two runs, 6,000 ticks | yes |
| Same frame digest on two runs, 60,000 ticks | yes |
| 6,000 ticks, a frame read every tick | 28 to 30 s, about 210 ticks/s |
| 60,000 ticks, a frame read every 60 ticks | 21 s, about 2,800 ticks/s |

The digest is a SHA-256 chain over the pixels of every captured frame.

## Limits found

- **The fork was too old.** On the day of the spike it sat 491 commits
  behind upstream with no code of its own, and pinned an Ebitengine
  without `exp/vmhost`. It had to be brought level first.
- **Experimental API.** `exp/vmhost` may change, and host and guest must
  be built against the same Ebitengine version.
- **A display is still needed.** The guest is headless, but the host
  needs a graphics context, so Linux CI needs a virtual display. Desktop
  only.
- **Two processes.** The host sees frames, cursor shape and the guest's
  output, not widget state. Checks on internal state run as assertions
  inside the guest, where a failure ends the guest and the host reports
  it, or the guest writes a state log for the host to compare.
- **Wall clock is not controlled.** Tick counts are exact, but code that
  reads the time of day is not repeatable.
- **Launch flakiness.** Ebitengine's notes say back-to-back launches
  sometimes fail. It did not happen in six runs here.
- **Speed is a floor.** The loop made one round trip per tick, with
  software rendering. Batched ticks were not measured.

## What it means

- The simulator is built on `exp/vmhost`. It drives upstream and the
  fork with the same script, so the two can be compared frame by frame.
- No patched Ebitengine, no input seam inside Guigui, and no request to
  upstream for a test input hook: it exists.
- A reproduction found by the simulator is a guest app plus a host
  script, both runnable against plain upstream.

## Decisions it led to

Both were taken on 2026-12-01.

1. The fork was merged with upstream main at `00a8a2c`.
2. The fork's contract lives in [`docs/hardening.md`](../hardening.md),
   and upstream's `AGENTS.md` got one line that points to it.
