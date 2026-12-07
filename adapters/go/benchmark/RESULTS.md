# Preliminary full-page HTTP benchmark

Source: ec2b21cbba4a37fa5c238b3ce78817ceac037f80.
Fedora, Intel Core Ultra 5 135U (previous Go benchmark CPU identification), Node 22.23.1, Next.js 16.3.6. Go build GOMAXPROCS=2, GOFLAGS=-p=2, GOTOOLCHAIN=local. Two synthetic listings, GET /search?q=thinkpad, loopback, four persistent HTTP clients, 100 requests per client per run, 20 warmup requests. Both servers running; Go measured first. No database.

| Runtime | Run | req/s | p50 ms | p95 ms | p99 ms |
|---|---:|---:|---:|---:|---:|
| Go | 1 | 3164.3 | .936 | 2.732 | 4.225 |
| Go | 2 | 3613.0 | .933 | 2.059 | 3.139 |
| Go | 3 | 3566.5 | .845 | 2.350 | 3.526 |
| Next | 1 | 161.0 | 23.619 | 33.060 | 41.572 |
| Next | 2 | 180.9 | 21.119 | 28.271 | 31.151 |
| Next | 3 | 194.5 | 19.141 | 26.313 | 36.692 |

Observed post-load process RSS: Go 15288 KiB, Next 159244 KiB. Uncompressed HTML: 737 and 5519 bytes respectively. Incremental builds: .82 and 3.99 seconds, peak RSS reported by time 168180 and 380892 KiB respectively.

These are preliminary measurements, not universal framework rankings. Styling, security headers and navigation differ. RSS excludes other processes; HTML excludes assets. No isolated cold start, clean build, browser LCP, or production capacity claim. No migration recommendation.
