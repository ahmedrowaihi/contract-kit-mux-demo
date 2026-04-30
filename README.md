# contract-kit-mux-demo

Demo consumer of [contract-kit](https://github.com/ahmedrowaihi/contract-kit) — multi-language client SDKs (Go / Kotlin / Swift) for the [Mux](https://www.mux.com/) API, generated end-to-end from [`https://www.mux.com/full-combined-spec.json`](https://www.mux.com/full-combined-spec.json).

> ⚠️ Not affiliated with Mux. Use Mux's [official SDKs](https://github.com/muxinc) for production. This repo exists to dogfood [`@ahmedrowaihi/openapi-{go,kotlin,swift}`](https://github.com/ahmedrowaihi/contract-kit) against a real-world spec and to demonstrate the [`sdk-regen` GitHub Action](https://github.com/ahmedrowaihi/contract-kit/tree/main/actions/sdk-regen).

## Layout

| Directory | Generator | Imports as |
| --- | --- | --- |
| [`go/sdk/`](./go/sdk) | [`@ahmedrowaihi/openapi-go`](https://www.npmjs.com/package/@ahmedrowaihi/openapi-go) | `github.com/ahmedrowaihi/contract-kit-mux-demo/go/sdk` |
| [`kotlin/sdk/`](./kotlin/sdk) | [`@ahmedrowaihi/openapi-kotlin`](https://www.npmjs.com/package/@ahmedrowaihi/openapi-kotlin) | `com.mux.sdk` |
| [`swift/sdk/`](./swift/sdk) | [`@ahmedrowaihi/openapi-swift`](https://www.npmjs.com/package/@ahmedrowaihi/openapi-swift) | `MuxSDK` (SwiftPM target) |

## Quick taste — Go

```go
import (
    "context"
    "fmt"
    "net/http"
    "os"

    mux "github.com/ahmedrowaihi/contract-kit-mux-demo/go/sdk"
)

func main() {
    client := &mux.APIClient{
        BaseURL: "https://api.mux.com",
        HTTP:    http.DefaultClient,
        Auth: map[string]mux.Auth{
            "accessToken": mux.BasicAuth(os.Getenv("MUX_TOKEN_ID"), os.Getenv("MUX_TOKEN_SECRET")),
        },
    }
    api := mux.NewNetHTTPAssetsAPI(client)

    resp, err := api.ListAssets(context.Background(), mux.RequestOptions{})
    if err != nil { panic(err) }
    fmt.Printf("%d assets\n", len(resp.Data))
}
```

## Regenerating

There's no local `pnpm gen` script — regen runs entirely in CI via the [`sdk-regen` GitHub Action](https://github.com/ahmedrowaihi/contract-kit/tree/main/actions/sdk-regen).

Trigger it from the **Actions → Regenerate SDKs** tab:

1. Click **Run workflow**
2. Pick a target — `all` (default), or one of `go` / `kotlin` / `swift`
3. The workflow opens a per-language PR (`regen/go`, `regen/kotlin`, `regen/swift`) with the diff against the current SDK.

Each PR is scoped to one language, so reviewers can land them independently.

## Why this exists

contract-kit's [`@ahmedrowaihi/openapi-{go,kotlin,swift}`](https://github.com/ahmedrowaihi/contract-kit) generators target stdlib-first idiomatic SDKs (Go: `net/http` + `encoding/json` + `context.Context`; Kotlin: OkHttp + kotlinx-serialization + `suspend`; Swift: URLSession + `Codable` + `async throws`). Real-world specs surface bugs that fixture-driven testing misses — Mux's spec, for example, was the first to flag PHP-style `timeframe[]` query param names and integer-valued enums (`0 | 90 | 180 | 270`). Keeping a real demo repo lets us catch the next class of issues before users do.
