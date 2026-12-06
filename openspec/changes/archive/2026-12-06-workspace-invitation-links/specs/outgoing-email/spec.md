# Spec Delta

## MODIFIED Requirements

### Requirement: Instance mail settings come only from the operator

The instance mail server SHALL use only values the operator supplied, plus the defaults this specification defines. In the published image, no host, credential, sender or security mode SHALL come from a file shipped inside the image or from an environment file present on the machine that built it. In particular, an unset `SMTP_SECURITY` SHALL never resolve to `none`, so credentials are never sent unencrypted unless the operator chose `none` explicitly.

#### Scenario: Real credentials without a security mode

- **WHEN** the published image starts with `SMTP_HOST`, `SMTP_PORT=587`, `SMTP_USER` and `SMTP_PASSWORD` set and no `SMTP_SECURITY`
- **THEN** the connection is upgraded with STARTTLS before the credentials are sent, and if the server does not offer the upgrade, the delivery fails without sending them

#### Scenario: No mail settings at all

- **WHEN** the published image starts without any `SMTP_*` variable
- **THEN** the settings screen reports the mail server as not configured, the sign-in screen offers no password reset link, a test message from the settings screen is refused because no mail server is configured, and creating a workspace invitation with an email address is refused with `email_not_configured`

#### Scenario: Sender left unset

- **WHEN** the published image starts with `SMTP_HOST=relay.example.com`, `SMTP_PORT=25` and no `SMTP_USER` or `SMTP_FROM`
- **THEN** the envelope sender is `noreply@relay.example.com`, and `databasus.com` appears nowhere in the sender
