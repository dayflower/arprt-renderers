#!/usr/bin/env python3
"""Generate the embedded Today assets from pinned upstream sources."""

import argparse
import hashlib
import io
import json
import re
import shutil
import tarfile
from pathlib import Path
from urllib.parse import urlsplit
from urllib.request import urlopen

CLDR_VERSION = "48.0.0"
CLDR_ARCHIVE = f"cldr-dates-full-{CLDR_VERSION}.tgz"
CLDR_SHA256 = "72fece9f1c86dc2a5e5ae71fdece65f0dc9907ce4371453b3033cb6ed0c2438b"
FONT_SLOTS = {
    "regular": "Regular.ttf",
    "italic": "Italic.ttf",
    "bold": "Bold.ttf",
    "boldItalic": "BoldItalic.ttf",
}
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


def validate_font_source(source, label):
    if not isinstance(source, dict):
        raise ValueError(f"{label} must be a source object")
    if source.keys() == {"path"}:
        path = source["path"]
        if not isinstance(path, str) or not path or Path(path).is_absolute():
            raise ValueError(f"{label} needs a nonempty relative path")
        return
    if source.keys() == {"url", "sha256"}:
        url = source["url"]
        if (
            not isinstance(url, str)
            or not url.startswith("https://")
            or not urlsplit(url).hostname
        ):
            raise ValueError(f"{label} needs an HTTPS URL")
        digest = source["sha256"]
        if not isinstance(digest, str) or not re.fullmatch(r"[a-fA-F0-9]{64}", digest):
            raise ValueError(f"{label} needs a 64-digit SHA-256")
        return
    raise ValueError(f"{label} needs either path or url and sha256")


def read_font_source(source, directory, cache):
    if "path" in source:
        return (directory / source["path"]).read_bytes()
    digest = source["sha256"].lower()
    return fetch(cache, digest, source["url"], digest)


def unique_fields(entries):
    fields = {}
    for key, value in entries:
        if key in fields:
            raise ValueError(f"duplicate manifest key: {key}")
        fields[key] = value
    return fields


def load_font_manifest(path, cache):
    manifest = json.loads(
        path.read_text(encoding="utf-8"), object_pairs_hook=unique_fields
    )
    if not isinstance(manifest, dict) or manifest.keys() != {
        "version",
        "fonts",
        "licenses",
    }:
        raise ValueError("font manifest must contain version, fonts and licenses")
    if type(manifest["version"]) is not int or manifest["version"] != 1:
        raise ValueError("font manifest version must be 1")
    fonts = manifest["fonts"]
    if not isinstance(fonts, dict) or fonts.keys() != FONT_SLOTS.keys():
        raise ValueError("fonts must contain regular, italic, bold and boldItalic")
    licenses = manifest["licenses"]
    if not isinstance(licenses, dict) or not licenses:
        raise ValueError("font manifest must contain at least one license")
    for filename in licenses:
        if (
            not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_.-]*", filename)
            or filename == "CLDR-LICENSE"
        ):
            raise ValueError(f"invalid font license filename: {filename!r}")
    for slot, source in fonts.items():
        validate_font_source(source, f"font {slot}")
    for filename, source in licenses.items():
        validate_font_source(source, f"license {filename}")

    return (
        {
            FONT_SLOTS[slot]: read_font_source(source, path.parent, cache)
            for slot, source in fonts.items()
        },
        {
            name: read_font_source(source, path.parent, cache)
            for name, source in licenses.items()
        },
    )


def prepare_fonts(cache, custom, default_manifest, manifest):
    if manifest is not None:
        return load_font_manifest(manifest, cache)

    slots = {name: custom / name for name in FONT_SLOTS.values()}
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
    return load_font_manifest(default_manifest, cache)


def prepare_assets(root, manifest):
    cache = root / "dist" / "assets-cache"
    cache.mkdir(parents=True, exist_ok=True)
    fonts, licenses = prepare_fonts(
        cache, root / "custom-fonts", root / "fonts.default.json", manifest
    )
    archive = fetch(
        cache,
        CLDR_ARCHIVE,
        f"https://registry.npmjs.org/cldr-dates-full/-/{CLDR_ARCHIVE}",
        CLDR_SHA256,
    )
    locales, cldr_license = generate_locales(archive)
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


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--font-manifest", help="JSON font manifest")
    args = parser.parse_args()
    try:
        prepare_assets(
            Path(__file__).resolve().parent,
            Path(args.font_manifest) if args.font_manifest else None,
        )
    except (OSError, ValueError) as error:
        parser.exit(1, f"{parser.prog}: {error}\n")


if __name__ == "__main__":
    main()
