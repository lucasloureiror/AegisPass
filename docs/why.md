# Why use AegisPass?

## What you need to trust

AegisPass relies on the operating system's cryptographic random source, Go's
standard library, the executable you run and the device that receives the
password. Generation makes no network requests. There is no remote entropy
provider, service account, quota, telemetry or update check in the CLI.

This removes a third party's ability to influence the distribution of
characters or observe when and how many passwords you generate. It also lets
you generate passwords during an outage or on a physically isolated machine.

A compromised OS, malicious binary or keylogger can still expose the result.
If the local random source is predictable, the generator has no independent
source to repair it. An air gap alone cannot establish that a machine is trustworthy.

## How each character is chosen

AegisPass calls [Go's crypto/rand.Int](https://pkg.go.dev/crypto/rand#Int)
with `crypto/rand.Reader` and the alphabet size. The returned index is uniform
from zero through the last valid index. The generator draws a fresh index for
each position. Repeated characters and recognizable patterns are possible.

The full alphabet has 82 distinct ASCII characters. It contains 26 lowercase
letters, 26 uppercase letters, 10 digits and these 20 symbols:

```text
!@#$%&*-_)(+={}[]<>?
```

Numeric mode uses just the 10 digits, including zero in the first position.

### Sites with composition rules

For `--standard`, AegisPass samples a complete password from the full alphabet.
It checks for an uppercase letter, a digit and a symbol. If any category is
missing, it clears the candidate and samples a fresh one. Every allowed string
has the same chance of being accepted because every original candidate has
the same probability. This is called rejection sampling.

The default mode already samples the entire alphabet uniformly. Use
`--standard` when a site requires that particular combination of characters.

## Interpreting the entropy estimate

For equally likely passwords, the estimate is the base-2 logarithm of the
number of allowed strings. With length L and alphabet size N, the unrestricted
space is N raised to the power L. In standard mode, AegisPass uses
inclusion-exclusion to subtract strings missing one or more required categories,
counting overlapping exclusions only once.

| Mode | Length | Theoretical bits per password |
| --- | ---: | ---: |
| Full alphabet | 15 | 95.36 |
| Full alphabet | 24 | 152.58 |
| Standard | 24 | 152.51 |
| Numeric | 24 | 79.73 |
| Numeric | 6 | 19.93 |

These figures describe the search space assuming independent uniform draws.
They cannot measure the actual quality of the operating system's random state,
predict a cracking time or account for a service truncating the password.
The estimate applies to each password separately, even in a batch.

## Failures and memory

If generation fails, AegisPass does not fall back to a clock, an ordinary
pseudorandom generator or a network source. A failed write stops the batch.
The [CLI guide](usage.md) explains how to handle partial output.

The CLI processes one password at a time. It writes a mutable byte buffer
directly to stdout and overwrites that buffer when the write returns, including
on a reported write error. It also clears rejected candidates and partially
generated buffers on returned random-source errors.

This limits the lifetime of the buffers under the program's control. The Go
runtime, operating system, terminal, clipboard manager or receiving process
can retain other copies. Abrupt process termination can prevent cleanup.

## What the project checks

`make check-offline` inspects transitive imports for the program and tests.
It rejects third-party packages and the Go networking packages `net`,
`net/*` and `crypto/tls`. This is a regression check on imports. It cannot
enforce an operating-system network policy or authenticate a downloaded binary.

Tests cover the alphabet, mode constraints, resampling, entropy calculations,
failed reads, output errors and invalid arguments. The tests use local data.
The physical quality of the OS entropy source is outside their scope.
