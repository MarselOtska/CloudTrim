# Private EBS audit

## Scope and evidence

The worker verifies the expected AWS account with STS before reading a secret or listing volumes. Its only inventory operation is DescribeVolumes. AWS signs requests using the default SDK credential chain. No credentials enter the public site.

Candidates are currently available, have no attachments and were **created** at least 30 days ago. Creation time cannot prove continuous detachment. A recently detached old disk can qualify. Presence of Protected, cloudtrim:protected or aws:backup:source-resource excludes a disk regardless of tag value. Validate backup policy and ownership independently. Nothing here authorizes deletion.

One operator-supplied rate covers a region and storage class in whole US cents per GiB-month. The optional catalog lookup below can fill missing rates. Both methods exclude IOPS, throughput, taxes and discounts. Missing, future or 31-day-old rates yield null amounts and a partial report. KnownUSDCents is a subtotal. Never interpret partial zero as proof of zero waste.

## Test without AWS

Use a disposable PostgreSQL 17 database. Set TEST_DATABASE_URL to its connection URI and run `go test -race -count=1 ./cmd/scanner`. The test applies the schema twice and writes a fixture. Without this variable the database test skips. Other tests use synthetic pages and an HTTP test server with fake credentials. CI supplies an isolated PostgreSQL service.

## Provision a private deployment

1. Use a dedicated account or isolated environment. Prepare private subnets, a Lambda security group with access to PostgreSQL and HTTPS to regional STS, Secrets Manager and EC2 through VPC endpoints or NAT. Permit database ingress only from the worker and authorized operators. Provide a subscribed regional SNS topic. Estimate endpoint, NAT, logging, alarm, secret and database charges first.
2. On an existing encrypted, backed-up database run `psql -v ON_ERROR_STOP=1 -f cmd/scanner/schema.sql` as the migration owner. Give the worker schema USAGE, table INSERT and SELECT on the two conflict key columns. Give a separate reporting role SELECT. Use a separate database per trust boundary. The account filter alone does not isolate database users.
3. Store the worker connection URI as the entire Secrets Manager SecretString under the default AWS managed key. Use `postgresql://USER:PASSWORD@HOST:5432/DB?sslmode=verify-full` with URL-encoded credentials and a trusted certificate. For a private CA, include the reviewed CA bundle in scanner.zip and set sslrootcert to its absolute /var/task path in the URI. Repackage after each build. Never place the URI in state or source.
4. Install Go, zip and OpenTofu. Run `make validate-infra`. Configure encrypted remote state with locking before shared use. The supplied configuration otherwise uses local state. Run `tofu -chdir=infra init` with the chosen backend. The deploying principal needs IAM role creation and PassRole, Lambda, EventBridge, CloudWatch and logging permissions. The runtime role is separate.
5. Supply an ignored infra/operator.tfvars file with account (12-digit string), region, subnets (list of private subnet IDs), security_group, database_secret_arn and alarm_topic_arn. Leave enabled false. Optional price_json is a JSON string with Region, Class, AsOf (UTC RFC3339) and CentsPerGiBMonth. Use a verified dated rate. The default omits all prices.
6. Run `tofu -chdir=infra plan -var-file=operator.tfvars -out=release.tfplan`. Review the account, permissions, network, costs and resource changes before applying `tofu -chdir=infra apply release.tfplan`. The module creates a single-region Lambda, execution role, log group, alarms and disabled daily EventBridge rule. It assumes the standard AWS partition.
7. Invoke with an authorized IAM operator using `aws lambda invoke --region eu-central-1 --function-name cloudtrim-scan --payload '{}' --cli-binary-format raw-in-base64-out /tmp/cloudtrim-result.json`. Adjust the region if necessary. Check FunctionError and the scan log. With reporting credentials run `psql -v account=YOUR_ACCOUNT -f cmd/scanner/latest.sql`. Verify coverage, price and volume IDs before enabling the daily schedule through another reviewed plan.

## Incident response

Filter /aws/lambda/cloudtrim-scan by scan_id. Logs retain 30 days. duration_ms measures elapsed worker time. Any missed region, unknown price, Lambda error or throttle in five minutes signals an incomplete or failed run. When scheduled, 26 hours without invocation signals a missed daily run with two hours of tolerance. Confirm SNS delivery during commissioning.

Check STS account, endpoint routing, secret access, certificate chain and database grants. For partial results check region permissions and rate dates. SDK requests have at most three attempts and each region gets 25 seconds. A failed page discards that region. A failed write returns an invocation error. After remediation invoke a new event and compare IDs. Treat duplicate log records as delivery attempts. The stored document is authoritative.

Disable scheduling before rollback. Rebuild the previous reviewed commit and inspect a new plan before applying. Restore backups into a separate database and compare latest account snapshots before switching the secret. Reports contain private volume IDs and persist until the database owner purges them. Set an organizational retention policy. To retire the stack review a destroy plan with the same variables. Database, secret, topic, networking and backups remain externally managed.

## Optional AWS catalog pricing

Set catalog_pricing to true in your private variables file, review the plan and permit outbound HTTPS to the AWS Price List endpoint in us-east-1. This grants pricing:GetProducts. The equivalent worker environment switch is AWS_PRICE_LOOKUP=true. A valid manual rate takes precedence. The worker looks up each remaining region and class once per scan, with a shared 20-second budget. Only a single matching AmazonEC2 Storage product with one untiered USD GB-Mo dimension qualifies. It retains microdollars and rounds each volume to the nearest cent. Ambiguous products and lookup failures remain unpriced. The catalog query time is the scan time, separate from a contractual price or historical bill.

## Private report viewer

Run this on a trusted workstation with private database connectivity. Create a SELECT-only PostgreSQL login limited to the intended reporting boundary. Supply REPORT_DATABASE_URL from a secret manager with sslmode=verify-full or use a local Unix socket. Set REPORT_ACCOUNTS to a comma-separated allowlist of up to ten 12-digit account IDs. Supply a random REPORT_PASSWORD of at least 24 characters through your local secret manager.

Run `make setup` followed by `go run ./cmd/reports`. Visit http://127.0.0.1:8418/ and sign in as reviewer. Stop with Ctrl+C and close the private browser session to clear cached Basic credentials. The server binds to loopback. Never expose or forward this HTTP endpoint. It uses one shared reviewer identity and has no per-user audit trail. Use an OIDC gateway with TLS and server-side per-user grants before offering hosted access.

The authenticated GET /api/v1/snapshots returns up to 20 newest reports per allowed account. Browser choices affect the current view only. Hide IDs masks labels and CSV output for presentations. It does not remove IDs from the underlying response. PDF uses the browser print dialog. Review exports before sharing. A dash means no comparable prior complete scan. A subtotal excludes unknown prices. Changes in inventory are not realized savings.

## Hosted report service with OpenID Connect

Setting OIDC_ISSUER selects a separate HTTPS listener on port 8443. The loopback Basic password and REPORT_ACCOUNTS are ignored. Register a confidential authorization-code client with the exact callback URL REPORT_ORIGIN/callback. Use a single trusted HTTPS issuer that supports S256 PKCE. Require MFA at the provider. Use the existing SELECT-only database role with verified TLS.

| Variable | Required value |
|---|---|
| REPORT_ORIGIN | External HTTPS origin without a trailing slash, e.g. https://reports.example.org |
| OIDC_ISSUER | Exact discovery issuer URL |
| OIDC_CLIENT_ID, OIDC_CLIENT_SECRET | Confidential client credentials from a secret manager |
| REPORT_GRANTS | JSON keyed by immutable issuer subject, e.g. {"subject-a":["000000000001"],"subject-b":["000000000002"]} |
| REPORT_CERT, REPORT_KEY | Paths to the mounted TLS certificate chain and private key |
| REPORT_DATABASE_URL | Least-privilege PostgreSQL connection string with sslmode=verify-full |

Build with `make setup && docker build -t cloudtrim-reports:local .`. Run with a private network, read-only filesystem, no Linux capabilities, a secret manager supplying the environment and read-only certificate mounts accessible to UID 65532. Forward HTTPS with the external Host intact. Restrict ingress to the intended organization. Never pass a populated env file in the build context. Store certificates outside the repository. Verify that subject A cannot see subject B's reports before enabling traffic.

The server checks issuer, audience, expiry and nonce through the OIDC verifier and callback logic. Login state expires after five minutes. Secure HttpOnly cookies contain random opaque references. Sessions expire within 30 minutes or at token expiry. Logout ends the CloudTrim session only. Provider logout is separate. This implementation keeps up to 4096 login and session records in memory. Use one replica, rate-limit login traffic upstream and restart after changing grants. Restart invalidates active sessions. An expired session requires reloading the private page. There is no shared session store or per-user audit history.

## Billing comparison

The private viewer accepts a normalized UTF-8 CSV up to 2 MB. Aggregate finalized EBS storage charges for one account by UTC calendar month, region and volume. Exclude taxes, credits, IOPS and throughput. Round each monthly aggregate to cents. Use two consecutive months, one row per key and a documented zero when no charge is confirmed. Do not infer zero from missing data. Raw AWS Cost and Usage Report files require preprocessing.

```csv
account,region,volume,month,usd
000000000001,eu-central-1,vol-0f218,2026-06,8.00
000000000001,eu-central-1,vol-0f218,2026-07,0.00
```

Select the matching volumes first. The comparison sums the selected scope and subtracts the earlier total from the later total. Files stay in browser memory. Changes to the selection clear the result. Verify billing periods and eligibility separately. Partial inventory and changes in unit price can confound attribution. Print the result for a record. The inventory CSV remains a separate estimate.
