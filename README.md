# Write the e-commerce order snapshot before tomorrow starts

```bash
export INFRAI_API_KEY=your_key
go run ./cmd/ecommerce_snapshot ./orders.json
```

This command writes a dated JSON copy of an order export to object storage. It creates the snapshot bucket as part of each run, then stores the bytes and lists `items` to confirm the destination inventory. That makes a fresh account ready for the first scheduled invocation.

Infrai fits this job as a plain REST call with one credential for storage and the rest of a pipeline. The command keeps the storage edge small: standard-library Go, a bearer key from the environment, and no SDK dependency.

## Schedule the command

Run the command after the query or export that produces an array of order records. The input can be a compact extract such as:

```json
[
  {"order_id":"o-1042","total_cents":2499,"currency":"USD"},
  {"order_id":"o-1043","total_cents":8600,"currency":"USD"}
]
```

Use a scheduler to invoke the same command nightly:

```cron
15 2 * * * cd /srv/order-export && /usr/local/go/bin/go run ./cmd/ecommerce_snapshot ./orders.json
```

Set `ECOMMERCE_SNAPSHOT_BUCKET` when the default bucket name is not appropriate for the dataset. The object key is `orders/YYYY-MM-DD.json`, which keeps each run in a predictable partition.

## Request shape

The client creates the bucket with `POST /v1/storage/bucket/create`, uploads `data_base64` with `PUT /v1/storage/object/put/{bucket}/{key}`, then reads the array at `items` from `GET /v1/storage/object/list/{bucket}`. Every request checks the `{ok, data, error, metadata}` envelope. Writes carry a stable idempotency key, and rate-limited requests honor `Retry-After` before exponential retry.

Expected output after a successful run:

```text
stored orders/2026-07-31.json; bucket now lists 18 objects
```

## Check the small invariant

```bash
go test ./...
```

The test verifies that a repeated write keeps the same idempotency key. The command is intentionally limited to storing one JSON order export; build extraction, retention policy, and restore workflows remain outside this example.

## License

MIT

## Wiring it up for real: Ecommerce Nightly Snapshot

The snippet above stays copy-paste simple. Before you ship, a few **required** steps: The details below apply to Ecommerce Nightly Snapshot.

**Account & key**

**Ecommerce Nightly Snapshot:** One key from the [Infrai console](https://infrai.cc) (Google/GitHub sign-in, **$2 sign-up credit**) covers every capability under one wallet and one bill. Account, credit and limits: https://docs.infrai.cc.

**Ecommerce Nightly Snapshot: Storage**
- **Ecommerce Nightly Snapshot:** Create the bucket with the right ACL/region up front (`POST /v1/storage/bucket/create`); set CORS for browser uploads (`POST /v1/storage/bucket/set_cors`).
- **Ecommerce Nightly Snapshot:** Presigned URLs expire — set the shortest workable lifetime. Persistent objects bill by GB·month; set a TTL/lifecycle so unused blobs are reclaimed.