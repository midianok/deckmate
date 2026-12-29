# Core HTTP contract, revision 1

Transport is HTTP over a Unix domain socket in a directory with owner-only permissions. Successful responses have status `200` and content type `application/json`.

| Method and path | Response |
| --- | --- |
| `GET /health` | `{"status":"ok"}` |
| `GET /version` | `{"service":"deckmate-core","version":"0.1.0"}` |

The version string changes with the core release. The Decky bridge exposes `get_version()` with the same response shape. The local browser harness maps `GET /api/version` to `GET /version` and returns HTTP `503` when the core cannot be reached.
