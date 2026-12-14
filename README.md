# bmi-range-reporter

Small command line reporter that turns a weight and height pair into a body
mass index value and the WHO category it falls into.

## Quick start

```
git clone https://github.com/cflpn/bmi-range-reporter
cd bmi-range-reporter
go build -o bmi .
./bmi --kg 70 --cm 175
```

Output:

```
BMI 22.9 (normal)
```

## Flags

| Flag | Type | Default | Meaning |
| --- | --- | --- | --- |
| `--kg` | float | 0 | Weight in kilograms |
| `--cm` | float | 0 | Height in centimetres |
| `--lb` | float | 0 | Weight in pounds |
| `--in` | float | 0 | Height in inches |
| `--json` | bool | false | Emit a JSON object |

Metric flags take precedence when both pairs are supplied. Every measurement
must be greater than zero, and a partial pair is rejected with exit code 1.

## Categories

| BMI | Category |
| --- | --- |
| below 18.5 | underweight |
| 18.5 to 24.9 | normal |
| 25 to 29.9 | overweight |
| 30 and above | obese |

Values are rounded to one decimal place for display; the category is chosen
from the unrounded value.

## JSON output

```
$ ./bmi --lb 154 --in 69 --json
{
  "bmi": 22.7,
  "category": "normal",
  "unit": "imperial"
}
```

## Exit codes

- `0` report printed
- `1` invalid or incomplete measurement
- `2` flag parsing error

## Tests

```
go test ./...
```

BMI ignores body composition and is only a coarse population-level screen.
The tool reads no configuration, writes no files, and makes no network calls.
