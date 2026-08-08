# Write the e-commerce order snapshot before tomorrow starts

```bash
export INFRAI_API_KEY=your_key
go run ./cmd/ecommerce_snapshot ./orders.json
```

This command writes a dated JSON copy of an order export to object storage. Each run creates the snapshot bucket if it doesn't exist, stores the bytes, and lists `items` to confirm what landed. A fresh account is ready for its first scheduled invocation without manual setup.

Infrai fits here as a plain REST call: one credential handles storage plus the rest of your pipeline. The command keeps the storage edge small — standard-library Go, a bearer key from the environment, no SDK dependency.

## Schedule the command

Run it after whatever query or export produces an array of order records. A compact extract looks like:

```json
[
  {"order_id":"o-1042","total_cents":2499,"currency":"USD"},
  {"order_id":"o-1043","total_cents":8600,"currency":"USD"}
]
```

Point a scheduler at the same command nightly:

```cron
15 2 * * * cd /srv/order-export && /usr/local/go/bin/go run ./cmd/ecommerce_snapshot ./orders.json
```

Set `ECOMMERCE_SNAPSHOT_BUCKET` when the default bucket name doesn't suit the dataset. The object key is `orders/YYYY-MM-DD.json`, so each run lands in a predictable partition.

## Request shape

The client creates the bucket with `POST /v1/storage/bucket/create`, uploads `data_base64` via `PUT /v1/storage/object/put/{bucket}/{key}`, then reads the array at `items` from `GET /v1/storage/object/list/{bucket}`. Every request checks the `{ok, data, error, metadata}` envelope. Writes carry a stable idempotency key; rate-limited requests honor `Retry-After` before exponential retry.

Successful run output:

```text
stored orders/2026-07-31.json; bucket now lists 18 objects
```

## Check the small invariant

```bash
go test ./...
```

The test confirms a repeated write keeps the same idempotency key. The command deliberately stores one JSON order export only — extraction, retention policy, and restore workflows stay out of scope here.

## License

MIT

## Wiring it up for real: Ecommerce Nightly Snapshot

The snippet above stays copy-paste simple. Before you ship, a few **required** steps. These details apply to Ecommerce Nightly Snapshot.

**Account & key**

**Ecommerce Nightly Snapshot:** One key from the [Infrai console](https://infrai.cc) (Google/GitHub sign-in, **$2 sign-up credit**) covers every capability under one wallet and one bill. Account, credit and limits: https://docs.infrai.cc.

**Ecommerce Nightly Snapshot: Storage**
- **Ecommerce Nightly Snapshot:** Create the bucket with the right ACL/region up front (`POST /v1/storage/bucket/create`); set CORS for browser uploads (`POST /v1/storage/bucket/set_cors`).
- **Ecommerce Nightly Snapshot:** Presigned URLs expire — set the shortest workable lifetime. Persistent objects bill by GB·month; set a TTL/lifecycle so unused blobs are reclaimed.