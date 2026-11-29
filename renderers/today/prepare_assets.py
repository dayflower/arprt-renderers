#!/usr/bin/env python3
"""Generate the embedded Today assets from pinned upstream sources."""

import hashlib
import io
import json
import re
import shutil
import tarfile
from pathlib import Path
from urllib.request import urlopen

CLDR_VERSION = "48.0.0"
CLDR_ARCHIVE = f"cldr-dates-full-{CLDR_VERSION}.tgz"
CLDR_SHA256 = "72fece9f1c86dc2a5e5ae71fdece65f0dc9907ce4371453b3033cb6ed0c2438b"
BARLOW_SOURCE = (
    "https://raw.githubusercontent.com/google/fonts/"
    "60824dce48f7dd28fe7d65559f2da1f6e04e585b/ofl/barlowcondensed"
)
BARLOW_SHA256 = {
    "Regular.ttf": "583cec5da3b84bc4dc7c9c72e2a565c94d34e431518b19d7e250b7830ad5f996",
    "Italic.ttf": "063615da0a64f318397de2afac330dfbfbbf4cdb562a9987cb72bfdcbd37ba7c",
    "Bold.ttf": "e476562ec9c1e16cf16475895b511f08c804f438cc9a9f80a44ea50a0eeb5b65",
    "BoldItalic.ttf": "d8694f65cd70c3e5e600ead37657aab0adb5f63b275d0c1f6f4a7046de222145",
    "Barlow-OFL.txt": "186d750eb496a4c17a76385f82be6aea2ac1cf2de074a811d63786cf374ea73f",
}
FONT_SLOTS = tuple(name for name in BARLOW_SHA256 if name.endswith(".ttf"))
WEEKDAYS = ("sun", "mon", "tue", "wed", "thu", "fri", "sat")
MONTHS = tuple(str(month) for month in range(1, 13))
DATE_FIELDS = {
    "d": "%-d",
    "dd": "%d",
    "M": "%-m",
    "MM": "%m",
    "MMM": "%b",
    "MMMM": "%B",
    "L": "%-m",
    "LL": "%m",
    "LLL": "%b",
    "LLLL": "%B",
}


def fetch(cache, name, url, sha256):
    path = cache / name
    if path.is_file():
        content = path.read_bytes()
        if hashlib.sha256(content).hexdigest() == sha256:
            return content
    with urlopen(url, timeout=60) as response:
        content = response.read()
    if hashlib.sha256(content).hexdigest() != sha256:
        raise ValueError(f"SHA-256 mismatch for {name}")
    path.write_bytes(content)
    return content


def convert_pattern(pattern):
    fields = []
    standalone = False
    for match in re.finditer(r"'(?:[^']|'')*'|([A-Za-z])\1*|.", pattern, re.DOTALL):
        token = match[0]
        if token.startswith("'"):
            literal = "'" if token == "''" else token[1:-1].replace("''", "'")
            fields.append(literal.replace("%", "%%"))
        elif match[1]:
            fields.append(DATE_FIELDS[token])
            standalone |= token in ("LLL", "LLLL")
        else:
            fields.append(token.replace("%", "%%"))
    return "".join(fields), standalone


def names(calendar, field, context, width, keys):
    values = calendar[field][context][width]
    return [values[key] for key in keys]


def generate_locales(archive):
    locales = {}
    with tarfile.open(fileobj=io.BytesIO(archive), mode="r:gz") as source:
        for item in source:
            match = re.fullmatch(r"package/main/([^/]+)/ca-gregorian\.json", item.name)
            if not match:
                continue
            tag = match[1]
            data = json.load(source.extractfile(item))
            calendar = data["main"][tag]["dates"]["calendars"]["gregorian"]
            pattern = calendar["dateTimeFormats"]["availableFormats"]["MMMMd"]
            date_format, standalone = convert_pattern(pattern)
            locale = {
                "dateFormat": date_format,
                "months": names(calendar, "months", "format", "wide", MONTHS),
                "shortMonths": names(
                    calendar, "months", "format", "abbreviated", MONTHS
                ),
                "weekdays": names(calendar, "days", "format", "wide", WEEKDAYS),
                "shortWeekdays": names(
                    calendar, "days", "format", "abbreviated", WEEKDAYS
                ),
            }
            if standalone:
                locale["defaultMonths"] = names(
                    calendar, "months", "stand-alone", "wide", MONTHS
                )
                locale["defaultShortMonths"] = names(
                    calendar, "months", "stand-alone", "abbreviated", MONTHS
                )
            locales[tag.lower()] = locale
        license_text = source.extractfile("package/LICENSE").read()
    return json.dumps(
        locales, ensure_ascii=False, sort_keys=True, separators=(",", ":")
    ), license_text


def prepare_fonts(cache, custom):
    slots = {name: custom / name for name in FONT_SLOTS}
    licenses = sorted(path for path in custom.glob("LICENSE*") if path.is_file())
    if any(path.exists() for path in slots.values()) or licenses:
        if not all(path.is_file() for path in slots.values()) or not licenses:
            raise ValueError(
                "custom fonts require all four slots and at least one LICENSE file"
            )
        return (
            {name: path.read_bytes() for name, path in slots.items()},
            {f"Font-{path.name}": path.read_bytes() for path in licenses},
        )

    files = {}
    for name, digest in BARLOW_SHA256.items():
        upstream = "OFL.txt" if name == "Barlow-OFL.txt" else f"BarlowCondensed-{name}"
        files[name] = fetch(cache, name, f"{BARLOW_SOURCE}/{upstream}", digest)
    license_text = files.pop("Barlow-OFL.txt")
    return files, {"Barlow-OFL.txt": license_text}


def main():
    root = Path(__file__).resolve().parent
    cache = root / "dist" / "assets-cache"
    cache.mkdir(parents=True, exist_ok=True)
    archive = fetch(
        cache,
        CLDR_ARCHIVE,
        f"https://registry.npmjs.org/cldr-dates-full/-/{CLDR_ARCHIVE}",
        CLDR_SHA256,
    )
    locales, cldr_license = generate_locales(archive)
    fonts, licenses = prepare_fonts(cache, root / "custom-fonts")
    assets = root / "assets"
    assets.mkdir(exist_ok=True)
    (assets / "locales.json").write_text(locales, encoding="utf-8")
    for name, content in fonts.items():
        (assets / name).write_bytes(content)
    license_dir = assets / "licenses"
    if license_dir.exists():
        shutil.rmtree(license_dir)
    license_dir.mkdir()
    licenses["CLDR-LICENSE"] = cldr_license
    for name, content in licenses.items():
        (license_dir / name).write_bytes(content)


if __name__ == "__main__":
    main()
