![Go Tests](https://github.com/lelledev/upaygo/workflows/Go/badge.svg)
![CodeQL Advanced](https://github.com/lelledev/upaygo/workflows/CodeQL%20Advanced/badge.svg)

# uPay in Golang

Payment Gateway Microservice in Golang

## Strong Customer Authentication (SCA)

Most online card payments in the European Economic Area and the UK need Strong
Customer Authentication, usually through 3D Secure. The migration periods are
over, so banks can decline payments that skip a required authentication.

| Region | Rules | Online card payments had to comply by |
| --- | --- | --- |
| EEA | PSD2, whose SCA rules apply since 14 September 2019 | [31 December 2020](https://www.eba.europa.eu/node/740) |
| UK | Payment Services Regulations 2017 | [14 March 2022](https://www.fca.org.uk/news/statements/deadline-extension-strong-customer-authentication) |

In December 2026 the EU signed [a new directive](https://data.consilium.europa.eu/doc/document/PE-72-2026-INIT/en/pdf)
and a companion regulation that will replace PSD2. They have a transition
period, so the PSD2 rules still apply for now.

This is a summary for developers, not legal advice. See
[Stripe's SCA guide](https://docs.stripe.com/strong-customer-authentication)
for what it means for your integration.

## Features

- Card payments with [Stripe Payment Intents](https://docs.stripe.com/payments/payment-intents)
- Separate steps to create, confirm, and then capture or cancel a payment
- Cards set up for later off-session payments
- Different Stripe API keys per currency
- No database

## Installation

You need Go, in the version that [go.mod](go.mod) names or newer, and a
[Stripe account](https://dashboard.stripe.com/register).

```bash
cp config.json.dist config.json
vi config.json # Add your Stripe keys

go run main.go -config=config.json
```

The service listens on `server.port` from the config file. The Swagger page is
at <http://localhost:8080/swagger/index.html> with the default port.

> [!WARNING]
> The API has no authentication of its own. Keep it on a private network, or
> behind a gateway that authenticates callers, and never expose it to the
> internet.

### Configuration

`stripe.api_keys` holds one pair of Stripe keys per currency. Write the
currency codes in capitals, such as `EUR`. A currency that isn't listed uses the
`default` keys, and fails if there are none.

`config.json` is ignored by Git, because it holds secret keys.

## API

The API is described in the OpenAPI 2.0 standard, in [docs/swagger.yaml](docs/swagger.yaml)
and [docs/swagger.json](docs/swagger.json). Any API client that reads OpenAPI can
import either file, and the running service shows it at `/swagger/index.html`.

| Method | Path | Parameters |
| --- | --- | --- |
| `POST` | `/payment_intents` | `currency`, `amount`, `payment_source`, `customer_reference` (optional) |
| `GET` | `/payment_intents/{id}` | `currency` |
| `POST` | `/payment_intents/{id}/confirm` | `currency` |
| `POST` | `/payment_intents/{id}/capture` | `currency` |
| `POST` | `/payment_intents/{id}/cancel` | `currency` |

- Send `POST` parameters as a form (`application/x-www-form-urlencoded`), and
  the `GET` parameter in the query string.
- `amount` is a whole number in the currency's
  [smallest unit](https://docs.stripe.com/currencies#zero-decimal), so `1099`
  means 10.99 EUR.
- `payment_source` is the ID of a Stripe PaymentMethod (`pm_...`).
- `customer_reference` is the ID of an existing Stripe customer (`cus_...`).
- `currency` selects the Stripe keys, so use the same one for every call about
  an intent.

For example, with a [Stripe test card](https://docs.stripe.com/testing):

```bash
curl http://localhost:8080/payment_intents \
  -d currency=EUR \
  -d amount=1099 \
  -d payment_source=pm_card_visa
```

Successful calls return the intent as JSON. Its ID is in `gateway_reference`,
and its Stripe status is in `status.gateway_reference`. Failed calls return
`{"error": "..."}` with a 4xx or 5xx status.

## How to use

*Example of a checkout web page*

1. The customer enters their card in Stripe Elements, and Stripe.js creates a
   PaymentMethod.
2. Your server creates an intent with the PaymentMethod's ID.
3. Your server confirms the intent.
4. Check the intent's status:
    - `requires_capture`: the payment is authorized, so go to step 5.
    - `requires_action`: the bank wants 3D Secure. Run
      [`stripe.handleCardAction`](https://docs.stripe.com/js/payment_intents/handle_card_action)
      in the browser, then confirm the intent again.
5. Run your own checkout logic, such as reserving stock.
6. Capture the intent if that worked, or cancel it if it didn't.

> [!IMPORTANT]
> `stripe.handleCardAction` needs the intent's `client_secret`, which this API
> doesn't return yet. Until it does, your server has to get it from Stripe with
> the intent's ID.

## Stripe client

All Stripe calls go through a per-currency client built by
`appconfig.GetStripeClientByCurrency` (the stripe-go `stripe.Client` API), so
the secret key is bound to the client instead of shared global state. The
deprecated global key (`stripe.Key`) and the legacy resource packages
(`stripe-go/v87/paymentintent`, `stripe-go/v87/customer`) must not be used:
the pre-commit hook and CI reject them.

## Development

Pre-commit hooks need Git 2.54 or newer, and run straight from the repository:

```bash
# Enable the hooks
git config --local include.path ../.github/hooks/gitconfig
# List them
git hook list --show-scope pre-commit
# Run them
git hook run pre-commit
```

The files in `docs/` are generated from the comments on the REST handlers. The
hooks update them, or you can do it yourself:

```bash
go run "github.com/swaggo/swag/cmd/swag@$(go list -m -f '{{.Version}}' github.com/swaggo/swag)" init
```

### Tests

```bash
# Unit tests
go test ./... -failfast -tags=unit

# Integration tests, which call Stripe: use test keys only
go test ./... -failfast -tags=stripe -config="$PWD/config.json"
```

## Security

Please report vulnerabilities privately, as described in
[SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)
