# loadtest

Et lille load-testing-værktøj skrevet i Go. Sender samtidige HTTP-
forespørgsler mod dine egne tjenester og rapporterer gennemstrømning
og svartider (p50/p95/p99).

## Brug

    go build
    ./loadtest -url http://localhost:8080 -c 50 -d 30s

| Flag       | Betydning                      | Standard |
|------------|--------------------------------|----------|
| `-url`     | Mål-URL (din egen tjeneste)    | —        |
| `-c`       | Antal samtidige workers        | 10       |
| `-d`       | Varighed, fx 30s, 1m           | 10s      |
| `-timeout` | Timeout pr. forespørgsel       | 10s      |
