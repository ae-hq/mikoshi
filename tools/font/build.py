"""Builds the typeface of Mikoshi from Instrument Sans.

It keeps one weight, and gives r, t and 1 the right angles of our stepped blocks.
Only needed to change the font, because the result is committed. It runs with uv
(https://docs.astral.sh/uv), on the variable font of
https://github.com/Instrument/instrument-sans:

    uvx --from 'fonttools[woff]' python tools/font/build.py \
        InstrumentSans.ttf packages/ui/src/fonts/mikoshi-grotesk.woff2
"""

import sys

from fontTools.pens.boundsPen import BoundsPen
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont

WEIGHT = 430
NAME = "Mikoshi Grotesk"

source, target = sys.argv[1:]
font = instantiateVariableFont(TTFont(source), {"wght": WEIGHT, "wdth": 100})
glyphs = font["glyf"]
metrics = font["hmtx"]
names = font.getBestCmap()


def bounds(character):
    pen = BoundsPen(font.getGlyphSet())
    font.getGlyphSet()[names[ord(character)]].draw(pen)
    return pen.bounds


left, _, right, ascender = bounds("l")
stem = right - left
x_height = bounds("x")[3]
cap_height = bounds("H")[3]
bar = round(stem * 0.88)  # Flat strokes are a little thinner, as in the rest of the font.


def draw(character, points, advance):
    """Replaces a letter, and gives its new width to the accented ones made from it."""
    points = [(round(x), round(y)) for x, y in points]
    pen = TTGlyphPen(None)
    pen.moveTo(points[0])
    for point in points[1:]:
        pen.lineTo(point)
    pen.closePath()
    name = names[ord(character)]
    glyphs[name] = pen.glyph()
    metrics[name] = (round(advance), min(x for x, _ in points))
    for other in font.getGlyphOrder():
        glyph = glyphs[other]
        if glyph.isComposite() and glyph.components[0].glyphName == name:
            metrics[other] = (round(advance), metrics[other][1])


end = left + stem * 2.55
draw(
    "r",
    [
        (left, 0),
        (left, x_height),
        (end, x_height),
        (end, x_height - bar),
        (left + stem, x_height - bar),
        (left + stem, 0),
    ],
    end + stem * 0.34,
)

arm = stem * 1.02
start = stem * 0.3
post = start + arm
end = post + stem + arm
top = x_height + (ascender - x_height) * 0.66
draw(
    "t",
    [
        (post, 0),
        (post, x_height - bar),
        (start, x_height - bar),
        (start, x_height),
        (post, x_height),
        (post, top),
        (post + stem, top),
        (post + stem, x_height),
        (end, x_height),
        (end, x_height - bar),
        (post + stem, x_height - bar),
        (post + stem, bar),
        (end, bar),
        (end, 0),
    ],
    end + stem * 0.34,
)

start = stem * 0.55
post = start + stem * 1.35
flag = cap_height - stem * 0.62
draw(
    "1",
    [
        (post, 0),
        (post, flag - bar),
        (start, flag - bar),
        (start, flag),
        (post, flag),
        (post, cap_height),
        (post + stem, cap_height),
        (post + stem, 0),
    ],
    post + stem + left * 0.9,
)

# Other forms of these letters would bring the old ones back.
del font["GSUB"]
for record in font["name"].names:
    if record.nameID in (1, 3, 4, 16):
        record.string = NAME
    elif record.nameID == 6:
        record.string = NAME.replace(" ", "")

font.flavor = "woff2"
font.save(target)
