# Operations Guide

## Current milestone

There is no long-running service in this repository. Workflow packages are
compiled into a RPA runtime/agent or imported by a consumer.

## Future workflow operations

When workflows are implemented, operators need:

- workflow name, version, maturity, risk and required channel capabilities;
- per-platform module version and compatibility with RPA core;
- structured failure classification (configuration, channel, platform rule,
  human required, retryable);
- no silent success when a platform rejects a publish/crawl;
- human-required states visible to the RPA runtime;
- evidence references and platform result IDs returned to the caller;
- rollback/migration notes when an action package changes behavior.

Credentials and platform sessions are owned by RPA/channel adapters, not by
workflow packages.
