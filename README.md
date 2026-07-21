# go-callsign-country

A Go package that looks up the country associated with an amateur radio callsign prefix.

## Installation

```sh
go get github.com/xfoguet/go-callsign-country
```

## Usage

Import the package and call `GetCountryFromCallsign` with a callsign. It returns the
matching country name, or an empty string if the prefix isn't recognized.

```go
package main

import (
	"fmt"

	callsigncountry "github.com/xfoguet/go-callsign-country"
)

func main() {
	country := callsigncountry.GetCountryFromCallsign("9M2AB")
	fmt.Println(country) // "West Malaysia"

	country = callsigncountry.GetCountryFromCallsign("unknown")
	fmt.Println(country) // "" (not found)
}
```

Lookups are case-insensitive:

```go
callsigncountry.GetCountryFromCallsign("9m2ab") // "West Malaysia"
callsigncountry.GetCountryFromCallsign("9M2AB") // "West Malaysia"
```

## Notes

- The function derives the country from the callsign's prefix, so it only needs the
  leading characters of a callsign to be present and correctly formatted.
- An empty or unrecognized prefix returns `""` rather than an error.
- The prefix is matched up through the first one or two digits found in the callsign,
  so callsigns need their full, correctly formatted prefix (including any digits) for
  a successful lookup.


## TODO
- Have a propper country struct with common fields: long name, short name, flag....
- Add methods to retrieve previous defined fields.
- Have a new struct as country as they are repeated per prefix.