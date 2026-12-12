"""Keep externally hosted status badges out of the downloadable manual."""


def on_page_markdown(markdown, page, **kwargs):
    if page.file.src_uri == "index.md":
        return "\n".join(
            line for line in markdown.splitlines()
            if not (line.startswith(("![", "[![")) and "](https://" in line)
        )
