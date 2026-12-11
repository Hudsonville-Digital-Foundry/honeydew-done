# Security policy

Honeydew holds the record of your house: who lives there, what's in it, documents and receipts, and guest links. Security reports get priority over feature work.

## Reporting a vulnerability

Report vulnerabilities privately through GitHub: open the repository's **Security** tab and choose **Report a vulnerability** (or go to <https://github.com/Hudsonville-Digital-Foundry/honeydew/security/advisories/new>). Only the maintainers can read the report.

Please don't open a public issue, pull request, or discussion about a vulnerability until a fix is released.

A useful report says which version or commit you ran, what an attacker can do and what access they need first (none, a guest link, a member login), and steps that show it against your own install.

## What to expect

Honeydew is maintained by a small team, so these are targets:

- We acknowledge a report within 3 business days.
- We tell you within 10 business days whether we accept it and how severe we think it is.
- We aim to release a fix for a critical or high severity issue within 14 days of accepting it.
- We publish a GitHub security advisory once the fix is out, and credit you there unless you'd rather not be named.

## Supported versions

Fixes go into the latest release only, so stay on the newest version.

## Scope

In scope: the code in this repository and the Docker image built from it. Out of scope: vulnerabilities in a dependency Honeydew doesn't reach, reports from automated scanners without a working example, social engineering, and denial of service by sending a large volume of traffic.

Test against your own install only, and stop and report as soon as you can show the issue.
