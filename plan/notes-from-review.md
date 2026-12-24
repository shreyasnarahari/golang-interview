# Topics without a home in Stages 2 and 3

`REVIEW.md` and `syllabus.txt` were deleted in Stage 1. Git history has them at `4793a54`. Almost everything in them was done, or is replaced by the stage plans. This list is what was left: topics that the current notes or question banks cover, and that neither `2-next.md` nor `3-later.md` mentions. Decide for each one whether a unit should take it, or whether it stays recall-only.

- **Swiss-table maps** (Go 1.24): groups, control words, tombstones, no shrinking. Source: `core-topics/02`. Possible home: `1-language/values-memory` or `3-runtime/allocation`.
- **Struct layout:** alignment, padding, and false sharing between cores. Source: `core-topics/04` and `14`. Possible home: `3-runtime/allocation` or `4-engineering/profiling`.
- **Embedding:** promotion, shadowing, ambiguity at equal depth. Source: `core-topics/04`. Possible home: `1-language/methods-interfaces`.
- **`sync.Map`:** when it beats a map with a mutex. Source: `core-topics/07`. Possible home: `2-concurrency/sync-atomics`.
- **`sync.Pool`:** ownership, reset, the victim cache, and why `-race` drops items. Source: `core-topics/14`. Possible home: `3-runtime/allocation`.
- **Fan-in, fan-out and generators** as named patterns. `lifetimes` and `channels-select` use them without saying so.
- **Reflection and struct tags.** `4-engineering/unsafe-cgo` replaces module 13, but its plan covers only `unsafe` and cgo.
- **`TestMain`.** Source: `core-topics/15`. Possible home: `4-engineering/testing`.
- **`unique`** (Go 1.23). Not covered anywhere today.
- **`html/template`, `encoding/json` and `database/sql`.** Not covered anywhere today, and common in real services. `4-engineering/http-service` is the closest unit.
