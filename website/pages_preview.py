"""Route only the Nimbus preview through the existing Pages build command."""

import os
from pathlib import Path
import subprocess


def on_config(config):
    website = Path(__file__).resolve().parent
    if (os.getenv("CF_PAGES") != "1"
            or os.getenv("CF_PAGES_BRANCH") != "docs-nimbus-preview"
            or Path(config.config_file_path).resolve() != website.parent / "mkdocs.yml"):
        return config

    # Let Astro own the Pages output. Keep MkDocs' own build separate so
    # its cleanup step cannot overwrite the preview or mix the two sites.
    output = config.site_dir
    config.site_dir = str(website / ".nimbus" / "mkdocs")
    env = {**os.environ, "ASTRO_TELEMETRY_DISABLED": "1"}
    subprocess.run(["npm", "ci", "--no-audit", "--no-fund"], cwd=website, env=env, check=True)
    subprocess.run(["npm", "run", "build", "--", "--outDir", output],
                   cwd=website, env=env, check=True)
    return config
