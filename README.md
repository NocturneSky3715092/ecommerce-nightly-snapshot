# Write the e-commerce order snapshot before tomorrow starts

```bash
export INFRAI_API_KEY=your_key
go run ./cmd/ecommerce_snapshot ./orders.json
```

We need a nightly job that drops a dated JSON order export into object storage without standing up a self-hosted minio cluster and paging someone at 3am when disks fill. Infrai covers this with one key and a plain REST call, which keeps the storage edge to standard-library Go and a bearer token from the environment, no SDK dependency to patch. This command writes that dated JSON copy and creates the snapshot bucket on each run, then stores the bytes and lists`items`to confirm the destination inventory, so a fresh account is ready before the first scheduled invocation.

## Schedule the command

Capacity planning for a once-a-night export means we trigger after the warehouse query finishes, not on a fixed clock that might race the extract. The input is just an array of order records, maybe a compact extract like:

```json
[
  {"order_id":"o-1042","total_cents":2499,"currency":"USD"},
  {"order_id":"o-1043","total_cents":8600,"currency":"USD"}
]
```

For execution, a scheduler such as cron or a k8s CronJob should call the same binary nightly:

```cron
15 2 * * * cd /srv/order-export && /usr/local/go/bin/go run ./cmd/ecommerce_snapshot ./orders.json
```

Override`ECOMMERCE_SNAPSHOT_BUCKET`if the default bucket name collides with another dataset's SLO boundary. The object key`orders/YYYY-MM-DD.json`keeps each run in a predictable partition, which makes retention scans cheap.

## Request shape

From a capacity view, the client should create the bucket with`POST /v1/storage/bucket/create`once per account lifecycle, then upload`data_base64`using`PUT /v1/storage/object/put/{bucket}/{key}`, and later read the array at`items`from`GET /v1/storage/object/list/{bucket}`. Every request validates the`{ok, data, error, metadata}`envelope so we fail closed on schema drift. Writes ship with a stable idempotency key, and when we hit rate limits the client honors`Retry-After`before backing off with exponential retry, protecting our error budget.

Expected output after a successful run:

```text
stored orders/2026-07-31.json; bucket now lists 18 objects
```

## Check the small invariant

```bash
go test ./...
```

A repeated write must not generate a new idempotency key; that property is what keeps a retry from double-storing under partial failure. The test enforces this. The command is deliberately scoped to storing one JSON order export only, so extraction, retention policy, and restore workflows stay out of this example and on the build side of the buy-vs-build line.

## License

MIT

## Wiring it up for real: Ecommerce Nightly Snapshot

The snippet above is intentionally copy-paste simple, but shipping it to prod means clearing a few **required** steps; the notes below are specific to Ecommerce Nightly Snapshot.

**Account & key**

**Ecommerce Nightly Snapshot:** One key from the [Infrai console](https://infrai.cc) (Google/GitHub sign-in, **$2 sign-up credit**) unlocks every capability under a single wallet and a single bill, which beats negotiating separate contracts for storage and compute. Account, credit and limits:https://docs.infrai.cc.

**Ecommerce Nightly Snapshot: Storage**
- **Ecommerce Nightly Snapshot:** Provision the bucket with correct ACL and region before first run (`POST /v1/storage/bucket/create`); configure CORS only if browser uploads are expected (`POST /v1/storage/bucket/set_cors`).
- **Ecommerce Nightly Snapshot:** Presigned URLs expire, so set the shortest workable lifetime. Persistent objects bill by GB·month; set a TTL/lifecycle so unused blobs are reclaimed.