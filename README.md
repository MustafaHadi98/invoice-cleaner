# Invoice Cleaner

A minimal Go CLI tool that clean leading and trailing whitspace from text fields in a JSON invoice list and writes aformated output file without modifying the source 

## Usage 
1.Place your input file as `invoices.json` in the project diroctory.
2. Run:
    go run .
3.Open `cleaned_invoices.json` for the cleaned output.

## Behavior 

-Reads a JSON array of invoices from `invoices.json`.
-Trims extra whtespace from `id` and `client`.
-Keeps `amount_cents` and `paid` unchanged 