# Frequently asked questions

## Does the CLI ever contact a service?

No. The executable uses the operating system's secure random source for all
modes. It has no HTTP client, remote provider or quota check. You can also
[build and test from local files](install.md) with the toolchain installed.

## Do I need to add a seed or type random characters?

No. The operating system supplies the randomness through Go's `crypto/rand`.
The CLI accepts no seed and has no fallback to timestamps or user input.

## Why did I get repeated characters?

Independent draws allow repeats. Removing every pattern that looks familiar
would exclude valid passwords. The [security model](why.md) explains which
strings are eligible in each mode.

## Is a standard password stronger?

At the same length, the standard mode has a slightly smaller search space
because it enforces composition rules. Use the default for unrestricted
fields and `--standard` when the service requires those categories.

## Can I use an eight-digit PIN as a password?

Eight digits allow only 100 million combinations, including leading zeros.
Prefer the default 24-character password for unrestricted fields. Keep
numeric output as text so consumers preserve leading zeros.

## Does AegisPass store my passwords?

The CLI does not create password files, send telemetry or copy passwords to
a clipboard. It clears its working buffer after each write. Your shell,
terminal scrollback, screen recorder, CI logs, swap or receiving application
may retain a copy. Use a trusted destination and keep secrets out of logs.

## Why did my old command fail?

The network options were removed, numeric and standard modes are mutually
exclusive, and invalid lengths now stop the command. See the
[migration guide](usage.md#migrating-from-v21).
