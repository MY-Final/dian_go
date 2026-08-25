# Document NapCat E2E Environment

## Goal

Document the optional NapCat OneBot 11 E2E environment in `AGENTS.md` without committing endpoints, tokens, AppSecrets, or other credentials.

## Acceptance

- Required `NAPCAT_*` environment variables are documented.
- Test group `346936752` is documented.
- NapCat is clearly distinguished from the official QQ Gateway.
- Connectivity and test commands reference the `napcat-qq-bot-dev` skill.

## Result

- Added a 390-word NapCat E2E section to `AGENTS.md`.
- Documented the current WebSocket endpoint, test group, environment variables, skill scripts, protocol distinction, and credential handling.
- Did not write the NapCat token or QQ AppSecret to the repository.
