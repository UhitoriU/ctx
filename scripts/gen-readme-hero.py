#!/usr/bin/env python3
"""Generate the animated README hero from the string-phone intro frames.

The frame table below must stay identical to the animations shipped in
`internal/tui/intro.go` and `install.sh`, so the README shows exactly what a
first install and a bare `ctx` actually render.

    python3 scripts/gen-readme-hero.py

Writes docs/assets/hero-dark.svg and docs/assets/hero-light.svg.
"""

from pathlib import Path

# (dog, cat, signal) — mirrors introFrames in internal/tui/intro.go.
FRAMES = [
    ("woof?", "...", "o---------------"),
    ("woof?", "...", "---o------------"),
    ("woof!", "...", "------o---------"),
    ("woof!", "...", "----------o-----"),
    ("woof!", "meow!", "---------------o"),
    ("...", "meow!", "-----------o----"),
    ("...", "meow!", "-------o--------"),
    ("woof!", "meow!", "---o------------"),
    ("connected", "connected", "-------o--------"),
]

FRAME_MS = 200
TAGLINE = "context travels better together"

# Palettes keep the background transparent so the hero sits on GitHub's own
# canvas in either theme.
THEMES = {
    "dark": {"ink": "#adbac7", "dim": "#636e7b", "say": "#6cb6ff", "ok": "#6bc46d", "word": "#adbac7"},
    "light": {"ink": "#24292f", "dim": "#8c959f", "say": "#0969da", "ok": "#1a7f37", "word": "#24292f"},
}

TOP, LINE_H, FONT, PAD = 26, 20, 15, 22
# Monospace advance is ~0.6em; the slack absorbs fonts that run a little wider.
CH = FONT * 0.6
SLACK = 1.04

ART_COLS = 42
WORDMARK = f"ctx  {TAGLINE}"

_art_w = ART_COLS * CH * SLACK
_word_w = len(WORDMARK) * CH * SLACK
VIEW_W = round(max(_art_w, _word_w) + 2 * PAD)
WORD_Y = TOP + 6 * LINE_H + 24
VIEW_H = WORD_Y + 12
X = round((VIEW_W - _art_w) / 2)
WORD_X = round((VIEW_W - _word_w) / 2)

ESC = {"&": "&amp;", "<": "&lt;", ">": "&gt;"}


def esc(text):
    return "".join(ESC.get(ch, ch) for ch in text)


def span(text, cls=None):
    if not text:
        return ""
    attr = f' class="{cls}"' if cls else ""
    return f"<tspan{attr}>{esc(text)}</tspan>"


def frame_lines(dog, cat, signal):
    """The six art rows. Geometry centers every cat row on column 38."""
    say = "ok" if dog == "connected" else "say"
    head = span("       ") + span(f"{dog:<9}", say) + span("                ") + span(f"{cat:>9}", say)

    dot = signal.index("o")
    wire = (
        span("  /        O=[_]")
        + span(signal[:dot], "dim")
        + span("o", "sig")
        + span(signal[dot + 1 :], "dim")
        + span("[_]=> ^ <")
    )

    return [
        head,
        span("   / \\__                            /\\_/\\"),
        span("  (    @\\___                       ( o.o )"),
        wire,
        span(" /   (_____/                        /   \\"),
        span("/_____/   U                        (_____)"),
    ]


def build(theme):
    c = THEMES[theme]
    total = len(FRAMES) * FRAME_MS
    slice_pct = 100 / len(FRAMES)

    groups = []
    for i, (dog, cat, signal) in enumerate(FRAMES):
        rows = "\n".join(
            f'    <text x="{X}" y="{TOP + n * LINE_H}">{line}</text>'
            for n, line in enumerate(frame_lines(dog, cat, signal))
        )
        groups.append(f'  <g class="f f{i}">\n{rows}\n  </g>')

    delays = "\n".join(
        f"    .f{i} {{ animation-delay: {i * FRAME_MS}ms }}" for i in range(len(FRAMES))
    )

    return f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {VIEW_W} {VIEW_H}" width="{VIEW_W}" height="{VIEW_H}" role="img" aria-label="A dog and a cat talking through a tin-can string telephone. The dog says woof, a signal travels along the string, the cat answers meow, and both ends read connected.">
  <style>
    text {{
      font-family: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, "Liberation Mono", monospace;
      font-size: {FONT}px;
      white-space: pre;
      fill: {c["ink"]};
    }}
    .dim {{ fill: {c["dim"]} }}
    .sig {{ fill: {c["say"]}; font-weight: 700 }}
    .say {{ fill: {c["say"]} }}
    .ok  {{ fill: {c["ok"]}; font-weight: 700 }}
    .wordmark {{ fill: {c["word"]}; font-weight: 700; letter-spacing: 1px }}
    .tagline {{ fill: {c["dim"]} }}

    /* One frame visible per {FRAME_MS}ms slice. Frame 0 is the static
       fallback wherever CSS animation does not run. */
    .f {{ opacity: 0; animation: cycle {total}ms steps(1, end) infinite }}
    .f0 {{ opacity: 1 }}
{delays}
    @keyframes cycle {{
      0%, {slice_pct:.4f}% {{ opacity: 1 }}
      {slice_pct + 0.0001:.4f}%, 100% {{ opacity: 0 }}
    }}

    /* Matches CTX_NO_ANIMATION=1: hold the final connected still. */
    @media (prefers-reduced-motion: reduce) {{
      .f {{ animation: none; opacity: 0 }}
      .f{len(FRAMES) - 1} {{ opacity: 1 }}
    }}
  </style>
{chr(10).join(groups)}
  <text x="{WORD_X}" y="{WORD_Y}"><tspan class="wordmark">ctx</tspan><tspan class="tagline">  {esc(TAGLINE)}</tspan></text>
</svg>
'''


def main():
    out = Path(__file__).resolve().parent.parent / "docs" / "assets"
    out.mkdir(parents=True, exist_ok=True)
    for theme in THEMES:
        path = out / f"hero-{theme}.svg"
        path.write_text(build(theme), encoding="utf-8")
        print(f"wrote {path.relative_to(path.parents[2])}")


if __name__ == "__main__":
    main()
