"""Cut the static face the profile's figure uses out of the upstream variable face.

Run by scripts/fonts.sh, which pins the input and fonttools:

    fonts.py OUT RedHatMono[wght].ttf

The face is instanced at the regular weight, then cut down to the characters below
with its hinting and its layout dropped: the program that draws the figure reads only
outlines and advances.
"""

import sys

from fontTools import subset
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer

# The characters the site's own subsets hold (mattburton.dev's scripts/fonts.sh,
# UNICODES): Latin through Latin Extended-A, the modifier letters and marks it names,
# general punctuation, the euro, trade mark and minus signs, the division slash, and the
# four arrows. A character the face lacks, such as the arrows, is skipped, and the
# figure refuses a title that needs one.
UNICODES = [
    *range(0x0000, 0x0180), 0x02BB, 0x02BC, 0x02C6, 0x02DA, 0x02DC, 0x0304, 0x0308, 0x0329,
    *range(0x2000, 0x2070), 0x20AC, 0x2122, *range(0x2190, 0x2194), 0x2212, 0x2215, 0xFEFF, 0xFFFD,
]


def main() -> None:
    out, mono = sys.argv[1:3]
    font = instancer.instantiateVariableFont(TTFont(mono), {"wght": 400}, updateFontNames=False)
    options = subset.Options()
    options.layout_features = []
    options.name_IDs = ["*"]
    options.name_languages = ["*"]
    options.hinting = False
    options.notdef_outline = True
    s = subset.Subsetter(options)
    s.populate(unicodes=UNICODES)
    s.subset(font)
    # Keep the upstream face's timestamps, so the same input saves the same bytes.
    font.recalcTimestamp = False
    path = f"{out}/RedHatMono-Regular.ttf"
    font.save(path)
    print(f"  {path}")


main()
