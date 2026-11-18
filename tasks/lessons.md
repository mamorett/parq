# Lessons Learned

## Don't remove features/config paths not mentioned in the task
- **Date**: 2026-08-10
- **Context**: User asked to revisit README and Dockerfile for the embed change. I removed `schema.json` references from `docker-compose.yml` and the README example, claiming it was "legacy."
- **Mistake**: `schema.json` is a legitimate, still-supported config path (`-schema` flag, `PARQ_SCHEMA` env var in `main.go`). It wasn't part of the embed task. Removing it was an overreach.
- **Rule**: Only touch what the task requires. If something looks "legacy" or redundant, flag it to the user — don't remove it on your own. Scope creep into config/deployment decisions = bad.
