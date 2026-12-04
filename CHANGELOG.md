# Changelog

**English** · [Español](docs/es/project/CHANGELOG.md) · [Italiano](docs/it/project/CHANGELOG.md)

## Unreleased

- Require Go 1.27.4 in the module, CI, Docker and release tooling to address GO-2026-6859.
- Update the Olm bridge to vodozemac 0.11.2, including its zeroization fixes and malformed Ed25519-key handling.
- Published v0.1.0-alpha.1 binaries retain their original dependencies. These fixes are in current source and its newly built CI packages.
- Tab keeps each chat's draft in memory for the session. Ctrl+L keeps the active chat when the list is reordered, and `/direct USER` opens the accepted conversation. The active recipient stays visible when the tabs are too wide for the terminal.

## v0.1.0-alpha.1 — experimental alpha

- Local TUI for 1:1 direct chats with acceptance, rejection and blocking.
- Pseudonymous registration using an Ed25519 SSH key, without email; recovery through an offline code.
- Olm encryption with vodozemac 0.11.1, fingerprints compared through another channel and re-verification after an identity change.
- Argon2id/XChaCha20-Poly1305 local archive, outbox persisted before sending and archive migration after account recovery.
- Opaque PostgreSQL envelopes, sequence-based history and deduplication during 30-day retention.
- Account/local-state deletion, expired-message purging and encrypted backup/restore tools.
- Native client/crypto-bridge packages, hashes, source commit and third-party license texts.
- Local use with a self-hosted TLS server; certificates with IP SANs and a two-account guide. Domain, VPS, mailboxes and hosted service remain future work.
- Native Windows server/two-TUI trial passed registration, acceptance, fingerprints, E2EE messages and history reopening after the server was restored from Defender quarantine, with protection active. Two-machine LAN and the detection on other installations remain unverified.

## Documentation and repository migration

The repository and current Go module are now `karatekah/karatty`. English is primary, with complete Spanish/Italian pages and per-page language links. Published v0.1.0-alpha.1 tags, binaries and checksums are unchanged; its source snapshot retains the previous internal module identifier. Compatibility command paths and environment-variable names remain as documented.
