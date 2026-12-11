# difftest

Sends the same requests to a Python ARTEMiS server (MariaDB) and to this server
(Postgres), compares the decoded responses, and then compares the rows of the
tables each scenario lists.

    bin/difftest -mysql 'root:pass@tcp(127.0.0.1:3306)/aime' \
                 -pg 'host=127.0.0.1 port=5432 user=postgres dbname=diana sslmode=disable' \
                 -py http://127.0.0.1:18090 -go http://127.0.0.1:18080 \
                 -seed tools/difftest/seed.json tools/difftest/scenarios/*.json

Both databases must start empty (freshly created, Python with its tables created,
Go migrated). `-seed` inserts the same users, cards, arcade, machines and static
data into both before the first scenario.

Comparison rules:

- Response bodies are decoded (zlib/JSON/form) and compared value by value; a float
  against an int (`1670.0` vs `1670`) counts as a mismatch, and list order counts
  unless a step lists the key in `unordered`.
- The Go server's `host:port` in responses is rewritten to the Python server's
  before comparing.
- Table rows are compared as sets with all columns, except those in a scenario's
  `ignoreColumns` (`table.column`, or `*.column` for every table).
- A scenario with `"steps": []` only compares tables, for example after running
  Python's `read.py` and `diana-read` on the same files into the two databases.

Scenarios: `core` (allnet, billing, mucha), `chuni`, `ongeki`, `mai2`, `cardmaker`.
They use different user ids, so all of them can run in one pass.

Never point `-mysql` at a production database: the scenarios write to it.
