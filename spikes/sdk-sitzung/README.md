# SDK session spike

This folder contains throwaway code for issue #198.
It also measures how a hanging account delays another account (issue #206, `accounts.go`).
It is not production code. Do not use it in the product.

`sdk-sitzung` signs in the real core of the 1Password SDK against a fake server in the same process.
It opens no socket: a fake `http.RoundTripper` answers each request.
It reads no token: the token is synthetic and belongs to no account.
Then it cuts off a request and shows if the same client or a new client works after that.

```sh
go run .
```

`go run . accounts <mode>` runs one measurement with two accounts; the report lists the modes.
`accounts.go` uses a private variable of the SDK. The product must not do this.

The reports are in `docs/explanation/spikes/90-sitzung-des-sdk.md` and `docs/explanation/spikes/91-kern-je-konto.md`.
