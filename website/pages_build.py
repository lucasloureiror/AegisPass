"""Build the hosted Nimbus site with the Pages project's MkDocs command."""

import os
from pathlib import Path
import subprocess


def on_config(config):
    website = Path(__file__).resolve().parent
    if (os.getenv("CF_PAGES") != "1"
            or Path(config.config_file_path).resolve() != website.parent / "mkdocs.yml"):
        return config

    # Keep MkDocs' cleanup step away from the publish directory.
    output = Path(config.site_dir)
    config.site_dir = str(website / ".nimbus" / "mkdocs")
    env = {**os.environ, "ASTRO_TELEMETRY_DISABLED": "1"}
    subprocess.run(["npm", "ci", "--no-audit", "--no-fund"], cwd=website, env=env, check=True)
    subprocess.run(["npm", "run", "build", "--", "--outDir", output],
                   cwd=website, env=env, check=True)

    if env.get("CF_PAGES_BRANCH") != "main":
        with (output / "_headers").open("a", encoding="utf-8") as headers:
            headers.write("\n/*\n  X-Robots-Tag: noindex\n")
    return config
