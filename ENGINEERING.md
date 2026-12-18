# Engineering notes

## Boundaries and decisions

- [Domain](web/domain.js) owns the fixture, protected-tag exclusion, integer cents and CSV quoting. An unknown price remains null. A protected archive never enters the candidate list. Dates, age and availability are fixture assumptions.
- [Controller](web/app.js) renders the same result for the receipt and export. The scenario lives in the URL. The public site stores excluded IDs under `ct-v1`. Clear that key to recover from malformed browser data.
- [Renderer](web/terrain.js) schedules contour redraws on scroll and resize. A [WebGL shader](web/shader.js) adds a displacement wash where supported. Reduced motion keeps the field still. DM Sans is self-hosted under its [font license](docs/font-license.txt).
- [Service](main.go) is a loopback-only single-process demonstration. No authentication or tenant isolation. Never expose it to the network. The browser remains responsible for prices and totals.

## Local API and recovery

```sh
curl http://127.0.0.1:8417/api/v1/review
curl -X PUT http://127.0.0.1:8417/api/v1/review -H 'Content-Type: application/json' -d '{"revision":0,"excluded":["vol-7b450"]}'
```

A fresh review has revision 0. Successful writes return the next revision and the full exclusion list. Only the three fixture IDs are accepted. Duplicate or invalid IDs yield 400. A stale revision yields 409. Choose **Scan again** to reload, reconcile and reapply the decision. A 500 means the write failed. Check directory permissions and free space before retrying.

The server serializes updates and renames a temporary file over review.db. Each line is a complete JSON revision. Restart replays the file. History grows indefinitely and each write copies it. There is no cross-process lock or power-loss durability guarantee. Stop the service before copying the file for backup or restoring a known good copy. Move it aside to start fresh. Reset in the UI retains history.

## Failure rehearsal

Select **Region denied**. Confirm that Dublin is absent and the CSV says partial. Select **Missing price** and verify that the unknown row is separate from known dollars. Return to Frankfurt to restrict scope. These scenarios do not implement retries or cloud telemetry.

## Contribution and release

Edit web sources, run `pnpm format`, rebuild with `pnpm build` and stage the generated docs directory. Run `make verify` before submitting a pull request. Review changes to lockfiles and font licenses. GitHub Pages publishes main /docs. Revert a faulty release with a reviewed revert commit. Disable Pages in repository settings for teardown. Report security issues privately to the maintainer and keep credentials out of issues and fixtures.

## Private inventory worker

The [scanner](cmd/scanner) has a separate trust boundary. AWS IAM controls invocation and PostgreSQL grants control reporting. The [operator guide](OPERATIONS.md) covers deployment and recovery. Public and local demo reviews never modify the private inventory.

```mermaid
flowchart LR
  EventBridge --> Lambda
  Lambda --> STS
  Lambda --> SecretsManager
  Lambda --> DescribeVolumes
  Lambda --> PostgreSQL
  Lambda --> CloudWatch
  CloudWatch --> SNS
```

A scheduled event ID identifies a snapshot within an account. A retry can repeat read calls. PostgreSQL keeps the first committed snapshot for that ID, including partial results. A fresh event is required for a corrected snapshot. One statement writes the complete JSON document. The account and time index supports latest-report retrieval. Use a normalized findings table if cross-scan analysis becomes frequent.

## From scan to decision

The operator starts a separate reports process. Its configured account list determines the query. A browser cannot expand it with URL parameters. The viewer fetches snapshots once and models decisions in memory, leaving the original scan immutable. The current snapshot is compared with the immediately preceding one only if both are complete. A rate change can affect that difference. Billing reconciliation still requires an external bill.

The public sample uses the same rendering code with a static synthetic dataset. The private HTML route and authenticated endpoint are served only by the reports binary. Secrets stay in server environment variables. There is no public deployment of the viewer API.
