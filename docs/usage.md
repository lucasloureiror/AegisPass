# How to use Aegis?

```text
aegis [options] [length] [options]
```

Starting with v3.0.1, options can go before or after the length, or on both
sides. For example, `aegis 30 --entropy` and `aegis --entropy 30` both
generate a 30-character password and report 190.73 bits on stderr.

Specify the length once (4–128) or omit it for 24 characters. Keep the count
with `--bulk`, as in `--bulk 2` or `--bulk=2`. The `--` separator ends option
parsing.

| Option | Effect |
| --- | --- |
| `--bulk N` | Generate 1 to 10 passwords, one per line. The default is 1. |
| `--numeric` | Draw from digits 0 through 9 only. Leading zeros are possible. |
| `--standard` | Require at least one uppercase letter, one digit and one of the 20 symbols. Lowercase is optional. |
| `--entropy` | Write the theoretical entropy in bits per password to stderr. |
| `--help`, `-h` | Print help and exit without generating a password. |

Choose at most one of `--numeric` and `--standard`. Without either option, the
generator draws from the full [82-character alphabet](why.md).

## Examples

```sh
aegis
aegis --standard 32
aegis --bulk 5 24 --entropy
aegis 8 --numeric
```

A password with fewer than 64 theoretical bits triggers a warning on stderr.
This threshold is an advisory choice for the CLI. It does not guarantee that
any particular length is safe for a given application. Short numeric codes
have a small search space. Use them only where a PIN is required.

## Using the output in scripts

During generation, stdout contains exactly one newline-terminated password
per successful write. Errors, warnings and entropy reports go to stderr.
Keep the streams separate. Do not log stdout or enable shell tracing around
password handling.

| Exit code | Meaning |
| ---: | --- |
| 0 | Generation completed or help was displayed. |
| 1 | The CLI caught a generation or output error. |
| 2 | The CLI rejected the arguments. No password was written. |

Check for **zero** before accepting any output. Other failures such as a
broken pipe or fatal runtime error may terminate the process differently.
With `--bulk`, each password is written immediately. A later error can leave
complete earlier lines or a partial final line. Discard the entire result if
the command fails.

## Migrating from v2.1

- Remove `--online` and `--credits`. Both flags now fail. All modes run locally.
- Set an explicit length if you need the old 15-character default. The
  maximum length increased from 35 to 128.
- Check the receiving site's symbol policy. All 20 symbols now count toward
  the `--standard` requirement.
- Fix malformed lengths, extra arguments or conflicting options. An invalid
  length no longer silently selects the default.
- Read diagnostics from stderr. Scripts that parsed warnings or quota lines
  from stdout should now read only passwords there.
