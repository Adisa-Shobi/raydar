# Security Policy

## Supported Versions

Security fixes are applied to the `main` branch and shipped continuously across the backend API, ML worker, admin portal, and latest mobile releases.

| Component | Supported |
| :--- | :--- |
| `main` branch (API, ML Worker, Admin, Landing) | :white_check_mark: |
| Latest released `raydar_mobile` version | :white_check_mark: |
| Older branches or releases | :x: |

## Reporting a Vulnerability

Please **do not** report security vulnerabilities through public GitHub issues, discussions, or pull requests.

Instead, report vulnerabilities privately using either:

1. **GitHub Private Vulnerability Reporting** via the **Security → Advisories → Report a vulnerability** tab on this repository (preferred).
2. **Email:** `accounts@hello.raydarhq.com` with the subject line `[Security] <short summary>`.

### What to Include

To help reproduce and remediate the issue quickly, please include:

- Affected component(s) and file path(s)
- Vulnerability class (e.g., auth bypass, RLS bypass, SSRF, injection, secret exposure)
- Step-by-step reproduction instructions or a minimal proof of concept
- Potential impact and any suggested remediation

### Response Timeline

- **Acknowledgment:** Within 48 hours of receipt.
- **Triage & Remediation:** Confirmed issues are prioritized based on severity, and we will coordinate disclosure with you once a fix is deployed.
