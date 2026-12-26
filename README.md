# PAR Infinity Go SDK

For Go 1.23 or newer.

[SDK page](https://par-infinity.com/developers/sdks/) | [API reference](https://par-infinity.com/developers/api/)

## Install

```bash
go get github.com/par-infinity/parinfinity-go
```

## Use

```go
client, err := parinfinity.New(os.Getenv("PARINFINITY_API_KEY"), nil) // portal: System > API Keys

sent, err := client.SendSMS(ctx, *parinfinity.NewSmsSend("12025550123", "Hello", "my-sms-account"))
// sent.OriginationMessageId.String, or .ArrayOfString for messages over 159 characters

orders, _, err := client.NumbersAPI.InboundOrders(ctx).PageNumber(1).PageSize(50).Execute()
```

Areas: `SMSAPI`, `AccountAPI`, `NumbersAPI`, `VoiceAPI`, `EmailAPI`, `WhatsAppAPI`, `MediaAPI`, `FlowAPI`, `AIAPI`.

Errors: `parinfinity.ErrorInfo(err)` gives the HTTP status and reason. Test for `ErrConnectionFailed`, `ErrResultUnknown` and `ErrInvalidSignature` with `errors.Is`.

Webhooks: `parinfinity.VerifyWebhook(secret, r.Header, rawBody, 0)` with the raw body, before parsing JSON.

## Good to know

- **Errors after a timeout:** "result unknown" means the request was sent but no answer came. It may have been processed: check before repeating a send, a call or an order, or you can be charged twice. "Connection failed" means it was never sent, so trying again is safe.
- **Rate limit:** on 429 the SDK waits as long as the API says and tries again, up to 3 times. It repeats nothing else that was sent.
- **Unknown IDs** give a 404 error.
- **Response signatures** are checked automatically.
- **Webhooks** can arrive more than once: ignore an `event_id` you already processed.
- Keep the API key on your server, never in an app or web page.

`bind_name` / `bindName` is the name of your SMS account in the portal. Every method is described in [docs](docs).

## License

MIT, see [LICENSE](LICENSE).
