# Security Policy

## Reporting a Vulnerability

Please **do not** open public GitHub issues for security vulnerabilities.

Report privately via [GitHub Security Advisories](../../security/advisories/new).

## Handling Credentials

**Never commit** any of the following:
- `config.json` (API credentials, bot token)
- `.env`
- `data/` (sessions = full Telegram account access, DB, proxies)
- `*.session`, `*.sqlite*`, `proxies.txt`

All of the above are listed in `.gitignore`.

If a credential is accidentally committed:
1. **Revoke immediately**
   - Telegram API: [my.telegram.org/apps](https://my.telegram.org/apps)
   - Bot token: @BotFather → `/revoke`
2. Rotate the credential in `config.json`
3. Rewrite git history (`git filter-repo`) and force-push

## Scope

Vulnerabilities involving credential leakage, session hijack, or malicious
proxy handling are in scope.
