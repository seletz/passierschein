# SDK session spike

This folder contains throwaway code for issue #198.
It is not production code. Do not use it in the product.

`sdk-sitzung` signs in the real core of the 1Password SDK against a fake server in the same process.
It opens no socket: a fake `http.RoundTripper` answers each request.
It reads no token: the token is synthetic and belongs to no account.
Then it cuts off a request and shows if the same client or a new client works after that.

```sh
go run .
```

The report is in `docs/explanation/spikes/90-sitzung-des-sdk.md`.
