# CloudTrim

Find the disk behind an AWS storage estimate, check why it was counted and export the numbers after review.

[Open the interactive demo](https://marselotska.github.io/CloudTrim/) · [Mobile screenshot](screenshots/390.png) · [Engineering notes](ENGINEERING.md)

![Interactive Frankfurt storage receipt](screenshots/1440.png)

## Try it in under a minute

A build cache and a weekly backup are both unattached. Would you remove both?

1. Open **Weekly backup** on the receipt. Check the observation and the fictional 14 June 2026 rate.
2. Select **Exclude volume**. The monthly estimate drops from $12 to $8. The 100 GB cache remains at $0.08 per GB-month.
3. Choose **Export CSV** in the workspace. Check the total and the absence of the backup.
4. Choose **Missing price**. The legacy disk appears without changing the known subtotal. **Reset demo** restores the original review.

Every resource is synthetic. Excluding a disk edits the estimate only. Real savings require a billing comparison after an authorized change.

## Run locally

Install Node 24, pnpm 12.9.1, Go 1.27.4 and Make. Chrome is needed for browser tests.

```sh
git clone https://github.com/MarselOtska/CloudTrim.git && cd CloudTrim
make setup
make dev
```

Open http://127.0.0.1:8417/ and use Ctrl+C to stop. Run `make verify` with that port free for Go race tests, vet, domain tests, formatting, build checks and desktop/phone Chrome flows. Browser tests regenerate screenshots. No AWS keys, database installation or external fonts are required.

## How a review works

```mermaid
sequenceDiagram
    Visitor->>Page: Exclude weekly backup
    alt GitHub Pages
        Page->>Browser storage: Save excluded IDs
    else Local Go server
        Page->>Go: PUT IDs and current revision
        Go->>Disk: Replace review history atomically
        Go-->>Page: Return next revision or conflict
    end
    Page->>Rules: Recalculate integer cents
    Rules-->>Page: Rows, coverage and subtotal
    Page->>Visitor: Receipt and matching CSV
```

The public demo stores decisions in this browser on this origin. The local service shares one review across tabs. Both use a fixed dataset. The failure scenarios illustrate missing coverage without contacting AWS.

## Private AWS scanner

[Operator guide](OPERATIONS.md) · [Go worker](cmd/scanner) · [OpenTofu configuration](infra)

A separate IAM-authenticated worker reads EBS inventory and saves account-scoped reports in PostgreSQL. CloudWatch tracks failures and incomplete coverage. GitHub Pages has no connection to those reports. The infrastructure requires an existing private database and network. No production deployment is implied.

## Review a week of storage decisions

[Compare sample scans](https://marselotska.github.io/CloudTrim/reports.html) across two synthetic accounts. The Studio example starts at $12 monthly or $144 annualized. Uncheck the 50 GiB volume to model $8 monthly. Switch to Research to see partial coverage. Print to PDF or export the selection as CSV.

The [private viewer](cmd/reports) uses a separate loopback process with an account allowlist and a read-only PostgreSQL login. See [setup and access limits](OPERATIONS.md#private-report-viewer). Public examples never query that process.

The landing page uses self-hosted Instrument Sans, DM Sans and IBM Plex Mono, an original WebGL wash and a procedural contour field. GSAP ScrollTrigger animates the storage stack. Lenis runs only for fine pointers on wide screens with motion enabled. Native anchors and the review controls work without those animations. See the [GSAP license](https://gsap.com/standard-license/) before redistribution.

## Access and billing

The private viewer also supports [HTTPS and OpenID Connect](OPERATIONS.md#hosted-report-service-with-openid-connect) with subject-specific account grants. The [billing comparison](OPERATIONS.md#billing-comparison) reads two months of normalized storage charges in the browser. Try **Compare sample charges** on the public report. A decline in charges is evidence to investigate, not proof of realized savings.

Run a mobile lab audit with `pnpm exec lighthouse https://marselotska.github.io/CloudTrim/ --chrome-flags="--headless" --output=html --output-path=/tmp/cloudtrim-audit.html`. Use multiple runs under comparable network and machine conditions. Lab scores do not establish field Core Web Vitals.
