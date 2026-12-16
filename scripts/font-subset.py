"""Rebuild the optional font assets with FontTools from unhinted Sarasa Mono SC 1.0.44."""
import sys
from pathlib import Path
from fontTools import subset
from fontTools.ttLib import TTFont

ranges = ("U+0020-007E,U+00A0-024F,U+0300-036F,U+0370-052F,U+1E00-1EFF,"
          "U+2000-206F,U+20A0-20CF,U+2100-214F,U+2190-22FF,U+2300-23FF,"
          "U+2500-259F,U+3000-303F,U+FF01-FF5E")
dest = Path(__file__).resolve().parents[1] / "assets" / "fonts"
for weight in ("Regular", "Bold"):
    font = TTFont(Path(sys.argv[1]) / f"SarasaMonoSC-{weight}.ttf", recalcTimestamp=False)
    options = subset.Options()
    options.layout_features = []
    options.hinting = False
    options.name_IDs = [0, 1, 2, 3, 4, 5, 6, 13, 14, 16, 17]
    cut = subset.Subsetter(options)
    cut.populate(unicodes=subset.parse_unicodes(ranges))
    cut.subset(font)
    names = font["name"]
    for entry in names.names:
        if entry.nameID in (1, 3, 4, 6, 16):
            label = "Tacode Mono"
            if entry.nameID in (3, 4):
                label += " " + weight
            elif entry.nameID == 6:
                label = "TacodeMono-" + weight
            entry.string = label.encode(entry.getEncoding())
    font.save(dest / f"TacodeMono-{weight}.ttf")
