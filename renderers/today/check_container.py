#!/usr/bin/env python3
"""Run offline tests and the shipped Today CLI under ARPRT Job restrictions."""

import argparse
import subprocess
import tempfile
from pathlib import Path

TODAY = Path(__file__).resolve().parent


def check(image, font_manifest):
    platform = subprocess.check_output(
        ["docker", "image", "inspect", "--format", "{{.Os}}/{{.Architecture}}", image],
        text=True,
    ).strip()
    assert platform in ("linux/amd64", "linux/arm64")
    with tempfile.TemporaryDirectory(prefix="today-check-") as directory:
        root = Path(directory)
        root.chmod(0o755)
        inputs, output = root / "inputs", root / "output"
        inputs.mkdir()
        output.mkdir(mode=0o777)
        output.chmod(0o777)
        subprocess.run(
            [
                "docker",
                "build",
                "--platform",
                platform,
                "--build-arg",
                f"FONT_MANIFEST={font_manifest}",
                "--target",
                "test-export",
                "--output",
                f"type=local,dest={inputs}",
                "-f",
                str(TODAY / "Dockerfile"),
                str(TODAY.parents[1]),
            ],
            check=True,
        )
        # The test binary launches /app/renderer, including its default paths.
        subprocess.run(
            [
                "docker",
                "run",
                "--rm",
                "--network=none",
                "--read-only",
                "--user=1000:1000",
                "--cap-drop=ALL",
                "--security-opt=no-new-privileges",
                "--ipc=none",
                "--pids-limit=64",
                "--memory=192m",
                "--cpus=0.5",
                "--env=TMPDIR=/arprt",
                "--env=TODAY_CLI=/app/renderer",
                "--mount",
                f"type=bind,src={output},dst=/arprt",
                "--mount",
                f"type=bind,src={TODAY / 'fixtures/render-context-v1.json'},dst=/arprt/context.json,readonly",
                "--mount",
                f"type=bind,src={TODAY / 'fixtures'},dst=/app/fixtures,readonly",
                "--mount",
                f"type=bind,src={TODAY / 'fixtures/render-context-v1.json'},dst=/input/context.json,readonly",
                "--mount",
                f"type=bind,src={inputs},dst=/tests,readonly",
                "--entrypoint=/tests/renderer.test",
                image,
                "-test.v",
                "-test.timeout=180s",
            ],
            check=True,
        )
        assert (output / "output.png").stat().st_uid == 1000
        assert not list(output.rglob(".today-*.tmp"))
    print(
        "PASS: offline tests and production CLI, default/custom paths, palettes and rotations"
    )


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--image", required=True)
    parser.add_argument(
        "--font-manifest", default="", help="JSON font manifest used to build the image"
    )
    args = parser.parse_args()
    check(args.image, args.font_manifest)
