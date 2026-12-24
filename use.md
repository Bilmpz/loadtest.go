# loadtest

Et lille load-testing-værktøj skrevet i Go. Sender samtidige HTTP-forespørgsler
mod dine egne tjenester og måler gennemstrømning og svartider (p50/p95/p99).

Bygget for at udforske Go's samtidighedsmodel: goroutines, kanaler og WaitGroup.

## Installation

Kræver [Go](https://go.dev/dl) installeret.

    git clone https://github.com/Bilmpz/loadtest.go.git
    cd loadtest.go
    go build

Det bygger en kørbar fil (`loadtest` på Mac/Linux, `loadtest.exe` på Windows).

## Brug

    ./loadtest -url http://localhost:8080 -c 50 -d 10s

På Windows:

    .\loadtest.exe -url http://localhost:8080 -c 50 -d 10s

| Flag       | Betydning                      | Standard |
|------------|--------------------------------|----------|
| `-url`     | Mål-URL (din egen tjeneste)    | —        |
| `-c`       | Antal samtidige workers        | 10       |
| `-d`       | Varighed, fx `30s`, `1m`       | 10s      |
| `-timeout` | Timeout pr. forespørgsel       | 10s      |

## Prøv det lokalt

Start en lille testserver i ét vindue:

    python -m http.server 8080

Kør så testen i et andet vindue:

    ./loadtest -url http://localhost:8080 -c 50 -d 10s

## Forstå resultatet