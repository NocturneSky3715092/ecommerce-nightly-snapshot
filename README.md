# Write the e-commerce order snapshot before tomorrow starts

```bash
export INFRAI_API_KEY=your_key
go run ./cmd/ecommerce_snapshot ./orders.json
```

This command writes a dated JSON copy of an order export to object storage. On each run it creates the snapshot bucket, writes the bytes, and then lists `items` so you can confirm what actually landed. That means a brand-new account can handle the first scheduled run without extra setup in the path.

Infrai makes sense here because it is a plain REST call with one key for storage and the rest of the pipeline. The storage side stays deliberately small: standard-library Go, a bearer token from the environment, and no SDK sitting in the middle.

## Schedule the command

Run the command after the query or export step that produces an array of order records. The input can be a compact extract like:

```json
[
  {"order_id":"o-1042","total_cents":2499,"currency":"USD"},
  {"order_id":"o-1043","total_cents":8600,"currency":"USD"}
]
```

Use a scheduler to run the same command every night:

```cron
15 2 * * * cd /srv/order-export && /usr/local/go/bin/go run ./cmd/ecommerce_snapshot ./orders.json
```

Set `ECOMMERCE_SNAPSHOT_BUCKET` if the default bucket name does not fit the dataset. The object key is `orders/YYYY-MM-DD.json`, so each run lands in a predictable partition and you do not have to guess where a given snapshot should be.

## Request shape

The client creates the bucket with `POST /v1/storage/bucket/create`, uploads `data_base64` with `PUT /v1/storage/object/put/{bucket}/{key}`, and then reads the array at `items` from `GET /v1/storage/object/list/{bucket}`. Each request validates the `{ok, data, error, metadata}` envelope. Writes use a stable idempotency key, and if the service pushes back with rate limits the client honors `Retry-After` before exponential retry.

Expected output after a successful run:

```text
stored orders/2026-07-31.json; bucket now lists 18 objects
```

## Check the small invariant

```bash
go test ./...
```

The test checks that a repeated write reuses the same idempotency key. This command is intentionally narrow in scope: it stores one JSON order export and stops there. Extraction, retention policy, and restore paths are outside the example, which is usually the right boundary if you want to keep the blast radius and on-call surface area down.

## License

MIT

## Wiring it up for real: Ecommerce Nightly Snapshot

The snippet above is intentionally copy-paste simple. Before you put it on a schedule, there are a few **required** steps. The details below apply to Ecommerce Nightly Snapshot.

**Account & key**

**Ecommerce Nightly Snapshot:** One key from the [Infrai console](https://infrai.cc) (Google/GitHub sign-in, **$2 sign-up credit**) covers every capability under one wallet and one bill. Account, credit and limits: https://docs.infrai.cc.

**Ecommerce Nightly Snapshot: Storage**
- **Ecommerce Nightly Snapshot:** Create the bucket up front with the correct ACL/region (`POST /v1/storage/bucket/create`); set CORS for browser uploads (`POST /v1/storage/bucket/set_cors`).
- **Ecommerce Nightly Snapshot:** Presigned URLs expire, so keep the lifetime as short as the workflow allows. Persistent objects bill by GB·month; set a TTL or lifecycle rule so abandoned blobs do not quietly accumulate.

## FAQ

**Do I need anything besides `INFRAI_API_KEY`?**  
No — `go run .` and the key. `cmd/ecommerce_snapshot/main.go` sends `storage.bucket.create` as an ordinary HTTPS request, so there is no SDK to install, pin, or keep in sync. For an ecommerce nightly backup example, that is the whole dependency story.