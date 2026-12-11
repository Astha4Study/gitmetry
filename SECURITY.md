# Security Policy

## Supported Versions

| Version | Supported |
| --- | --- |
| 1.x | ✅ |

## Reporting a Vulnerability

If you discover a security issue (for example, token leakage, command
injection, or unsafe file handling), please report it privately instead of
opening a public issue.

- Open a private security advisory on GitHub, or
- Contact the maintainers directly.

Please include:

- A description of the issue and its impact
- Steps to reproduce
- Affected version(s)

We will acknowledge your report as soon as possible and coordinate a fix and
disclosure timeline.

## Token Safety

Gitmetry never writes your `GITHUB_TOKEN` to logs or exported reports. To keep
your token safe:

- Prefer a fine-grained, read-only token.
- Store the token in an environment variable or a `.env` file that is
  **git-ignored**.
- Never commit `.env` files.
- Rotate the token immediately if it is exposed.
