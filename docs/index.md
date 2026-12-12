# Generate passwords offline

AegisPass is a command-line password generator for Linux, macOS and Windows.
Once the executable is on your machine, you can disconnect the network and
use every feature. AegisPass uses only the Go standard library.

## Generate your first password

```sh
aegis
```

The default is 24 random characters drawn from 82 letters, digits and symbols.
That gives about **152.58 bits** of theoretical entropy. The password appears
on your terminal, where it may remain in scrollback.

| If you need… | Run |
| --- | --- |
| At least one uppercase letter, digit and symbol | `aegis --standard` |
| A 32-character password | `aegis 32` |
| Five separate passwords | `aegis --bulk 5` |
| Digits only | `aegis --numeric 24` |
| An entropy estimate alongside the password | `aegis --entropy` |

## Choose a starting point

- [Build from source without network access](install.md)
- [Use AegisPass in scripts or update an older command](usage.md)
- [Understand the generator and its trust assumptions](why.md)
- [Check the FAQ](faq.md)

AegisPass is available under the Apache License 2.0. The
[source repository](https://github.com/lucasloureiror/AegisPass) includes
this manual in the `docs` directory.
