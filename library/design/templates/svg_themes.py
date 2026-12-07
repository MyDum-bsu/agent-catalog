#!/usr/bin/env python3
"""Standalone stdlib-only SVG chart primitives for four document themes.

Themes:
  - tufte      : Frameless range-frame plots (warm cotton paper, navy/terracotta/sage)
  - economist  : Editorial grid plots (red top tag, horizontal gridlines, crisp sans)
  - dark3b1b   : Dark graphite plots (layered double-stroke curves, zero SVG filters)
  - sketchnote : Graph-paper drafting cards (Okabe-Ito colorblind-safe palette)

All SVG output avoids <filter> and <mask> for identical rendering across PDF viewers.
Run directly (`python3 svg_themes.py`) to emit a small self-contained demo SVG to stdout.
"""

from __future__ import annotations

import math
from html import escape


def mix_hex(c1: str, c2: str, t: float) -> str:
    h1, h2 = c1.lstrip("#"), c2.lstrip("#")
    r1, g1, b1 = int(h1[0:2], 16), int(h1[2:4], 16), int(h1[4:6], 16)
    r2, g2, b2 = int(h2[0:2], 16), int(h2[2:4], 16), int(h2[4:6], 16)
    return f"#{int(r1 + (r2 - r1) * t):02X}{int(g1 + (g2 - g1) * t):02X}{int(b1 + (b2 - b1) * t):02X}"


THEMES: dict[str, dict] = {
    "tufte": {
        "style": "tufte",
        "dark": False,
        "bg": "#FAF6EE",
        "panel": "#FAF6EE",
        "ink": "#1E1915",
        "muted": "#5E5449",
        "grid": "#DFD7C6",
        "axis": "#3A3229",
        "primary": "#1E4B7A",
        "secondary": "#A64632",
        "accent": "#486052",
        "gold": "#9C6B21",
        "band1": "#DCE5EE",
        "band2": "#EAEFE9",
        "font_ui": "Lato",
        "font_title": "EB Garamond",
    },
    "economist": {
        "style": "economist",
        "dark": False,
        "bg": "#FFFFFF",
        "panel": "#FFFFFF",
        "ink": "#141414",
        "muted": "#5A5A5A",
        "grid": "#DFDCD4",
        "axis": "#141414",
        "primary": "#1D3557",
        "secondary": "#C1121F",
        "accent": "#2A6F97",
        "gold": "#B5651D",
        "band1": "#D6E3EE",
        "band2": "#EBF1F6",
        "font_ui": "Lato",
        "font_title": "Rubik",
    },
    "dark3b1b": {
        "style": "dark3b1b",
        "dark": True,
        "bg": "#14161B",
        "panel": "#111318",
        "ink": "#ECE8DF",
        "muted": "#959DAD",
        "grid": "#252B36",
        "axis": "#475166",
        "primary": "#58C4DD",
        "secondary": "#F4C44E",
        "accent": "#69D19E",
        "gold": "#B49AF5",
        "band1": "#1E3340",
        "band2": "#182732",
        "font_ui": "Lato",
        "font_title": "Lato",
    },
    "sketchnote": {
        "style": "sketchnote",
        "dark": False,
        "bg": "#F7F3E8",
        "panel": "#FBF8F0",
        "ink": "#231F1B",
        "muted": "#5E574D",
        "grid": "#E5DEC9",
        "axis": "#231F1B",
        "primary": "#0072B2",
        "secondary": "#D55E00",
        "accent": "#009E73",
        "gold": "#CC7900",
        "band1": "#DCEBF3",
        "band2": "#EAF3FA",
        "font_ui": "Lato",
        "font_title": "Lato",
    },
}


class SvgDoc:
    """Minimal vector drawing surface with theme-aware panels and zero SVG filters."""

    def __init__(self, w: float, h: float, theme: str | dict = "sketchnote"):
        self.w = w
        self.h = h
        self.th = THEMES[theme] if isinstance(theme, str) else theme
        self.parts: list[str] = []
        self.rect(0, 0, w, h, fill=self.th["bg"], stroke="none")
        if self.th["style"] == "sketchnote":
            for x in range(16, int(w), 16):
                self.line(x, 0, x, h, "#EFE9DA", 0.55)
            for y in range(16, int(h), 16):
                self.line(0, y, w, y, "#EFE9DA", 0.55)

    def add(self, raw_svg: str) -> None:
        self.parts.append(raw_svg)

    def rect(
        self, x: float, y: float, w: float, h: float, fill: str,
        stroke: str = "none", sw: float = 1.0, rx: float = 0.0,
    ) -> None:
        rx_a = f' rx="{rx:.1f}"' if rx > 0 else ""
        st_a = f' stroke="{stroke}" stroke-width="{sw:.2f}"' if stroke != "none" else ""
        self.add(f'<rect x="{x:.1f}" y="{y:.1f}" width="{w:.1f}" height="{h:.1f}"{rx_a} fill="{fill}"{st_a}/>')

    def line(
        self, x1: float, y1: float, x2: float, y2: float,
        stroke: str, sw: float = 1.2, dash: str | None = None,
    ) -> None:
        da = f' stroke-dasharray="{dash}"' if dash else ""
        self.add(f'<line x1="{x1:.1f}" y1="{y1:.1f}" x2="{x2:.1f}" y2="{y2:.1f}" stroke="{stroke}" stroke-width="{sw:.2f}"{da}/>')

    def polyline(
        self, pts: list[tuple[float, float]], stroke: str, sw: float = 1.8,
        fill: str = "none", dash: str | None = None, close: bool = False, glow: bool = False,
    ) -> None:
        d = " ".join(f"{'M' if i == 0 else 'L'}{x:.1f},{y:.1f}" for i, (x, y) in enumerate(pts))
        if close:
            d += " Z"
        da = f' stroke-dasharray="{dash}"' if dash else ""
        if glow and self.th["dark"] and stroke != "none":
            glow_col = mix_hex(stroke, self.th["panel"], 0.65)
            self.add(
                f'<path d="{d}" fill="none" stroke="{glow_col}" stroke-width="{sw * 3.1:.2f}" '
                f'stroke-linejoin="round" stroke-linecap="round"{da}/>'
            )
        self.add(
            f'<path d="{d}" fill="{fill}" stroke="{stroke}" stroke-width="{sw:.2f}" '
            f'stroke-linejoin="round" stroke-linecap="round"{da}/>'
        )

    def dot(self, x: float, y: float, r: float, fill: str, stroke: str | None = None, sw: float = 1.0) -> None:
        st = stroke if stroke is not None else self.th["ink"]
        st_a = f' stroke="{st}" stroke-width="{sw:.2f}"' if st != "none" else ""
        self.add(f'<circle cx="{x:.1f}" cy="{y:.1f}" r="{r:.2f}" fill="{fill}"{st_a}/>')

    def text(
        self, x: float, y: float, txt: str, size: float = 9.0, weight: int = 600,
        fill: str | None = None, anchor: str = "start", family: str | None = None,
        italic: bool = False, halo: bool = False,
    ) -> None:
        col = fill or self.th["ink"]
        fam = family or self.th["font_ui"]
        if halo:
            mult = 0.42 if fam == "Caveat" else 0.50
            ew = max(20.0, len(txt) * size * mult + 6.0)
            eh = size + 4.0
            rx = x - 3.0 if anchor == "start" else (x - ew + 3.0 if anchor == "end" else x - ew / 2.0)
            ry = y - size * 0.90 - 1.2
            self.rect(rx, ry, ew, eh, fill=self.th["panel"], stroke="none", rx=2.5)
        it = ' font-style="italic"' if italic else ""
        self.add(
            f'<text x="{x:.1f}" y="{y:.1f}" font-family="{fam}, sans-serif" font-size="{size:.1f}" '
            f'font-weight="{weight}"{it} fill="{col}" text-anchor="{anchor}">{escape(txt)}</text>'
        )

    def panel_header(
        self, x: float, y: float, w: float, h: float, title: str,
        subtitle: str = "", accent_col: str | None = None,
    ) -> None:
        st = self.th["style"]
        ac = accent_col or self.th["primary"]
        if st == "tufte":
            self.line(x, y, x + w, y, self.th["grid"], 0.8)
            self.text(x, y + 14, title, size=10.6, weight=700, family="EB Garamond", fill=self.th["ink"])
            if subtitle:
                self.text(x + w, y + 14, subtitle, size=7.8, weight=500, family="Lato", fill=self.th["muted"], anchor="end")
        elif st == "economist":
            self.line(x, y, x + w, y, self.th["axis"], 1.1)
            self.rect(x, y, 22, 4.5, fill=self.th["secondary"])
            self.text(x, y + 18, title, size=9.8, weight=800, family="Rubik", fill=self.th["ink"])
            if subtitle:
                self.text(x, y + 29, subtitle, size=7.6, weight=500, family="Lato", fill=self.th["muted"])
        elif st == "dark3b1b":
            self.rect(x, y, w, h, fill=self.th["panel"], stroke="#2B3240", sw=1.1, rx=6.0)
            self.rect(x + 12, y, 42, 2.6, fill=ac)
            self.text(x + 12, y + 17, title, size=9.4, weight=700, family="Lato", fill=self.th["ink"])
            if subtitle:
                self.text(x + w - 12, y + 17, subtitle, size=7.6, weight=500, family="Lato", fill=self.th["muted"], anchor="end")
        else:
            wash = mix_hex(ac, "#FFFFFF", 0.78)
            self.rect(x, y, w, h, fill=self.th["panel"], stroke=self.th["ink"], sw=1.25, rx=5.0)
            self.rect(x + 1, y + 1, w - 2, 22, fill=wash, stroke="none", rx=4.0)
            self.line(x, y + 23, x + w, y + 23, self.th["ink"], 0.9)
            self.text(x + 9, y + 15.3, title, size=9.0, weight=800, family="Lato", fill=self.th["ink"])
            if subtitle:
                self.text(x + w - 9, y + 15.3, subtitle, size=7.6, weight=600, family="Lato", fill=self.th["muted"], anchor="end")

    def to_svg(self) -> str:
        return (
            f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {self.w:.0f} {self.h:.0f}" '
            f'width="{self.w:.0f}" height="{self.h:.0f}">\n' + "\n".join(self.parts) + "\n</svg>\n"
        )


def mapper(x0: float, y0: float, w: float, h: float, xmin: float, xmax: float, ymin: float, ymax: float):
    def px(v: float) -> float:
        return x0 + (v - xmin) / (xmax - xmin) * w

    def py(v: float) -> float:
        return y0 + h - (v - ymin) / (ymax - ymin) * h

    return px, py


def demo_svg(theme_name: str = "sketchnote") -> str:
    doc = SvgDoc(420, 180, theme_name)
    th = doc.th
    doc.panel_header(8, 8, 404, 164, "Synthetic Demo Series", "mean and ±1σ band", th["primary"])
    px, py = mapper(42, 42, 356, 114, 0, 40, -1.6, 1.6)
    doc.rect(42, py(1.0), 356, py(-1.0) - py(1.0), fill=th["band1"])
    doc.line(42, py(0.0), 398, py(0.0), th["axis"], 1.0, dash="3 3")
    pts = [(px(i), py(math.sin(i / 4.5) * 0.95)) for i in range(41)]
    doc.polyline(pts, th["primary"], 2.0, glow=True)
    return doc.to_svg()


if __name__ == "__main__":
    print(demo_svg("sketchnote"))
