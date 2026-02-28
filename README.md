# Currency Converter (BRL)

A simple CLI tool that converts an amount in **BRL** to another currency using exchange rates stored in a local `rates.json` file.

## Requirements

- The `convert` executable (provided in this project’s releases/distribution)
- A `rates.json` file in the same directory where you run `convert`

## rates.json format

Example:

```json
{
  "base": "BRL",
  "date": "2026-02-28T00:00:00Z",
  "rates": {
    "USD": 0.20,
    "EUR": 0.18,
    "GBP": 0.15
  }
}
```

- `base`: base currency (this project assumes BRL)
- `date`: date of the rates
- `rates`: a map where keys are currency codes (e.g. `USD`) and values are conversion rates from **BRL -> currency**

## Usage

Run:

```bash
./convert <amount_in_brl> <currency_code>
```

Example:

```bash
./convert 100 usd
```

Output example:

```text
100.00 BRL is equal to 20.00 USD.
```

## Notes

- Currency codes are matched case-insensitively (the input is converted to uppercase internally).
- If a currency is not available, the program prints the available currency codes from `rates.json` and exits.

## Troubleshooting

### "Could not read rates file."
Make sure `rates.json` exists in the current directory (the directory you are running `./convert` from).