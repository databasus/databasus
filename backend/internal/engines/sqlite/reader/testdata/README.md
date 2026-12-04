# SQLite reader fixtures

## `sqlite-3.7.17-schema-format-1.db`

A database written by SQLite 3.7.17, the oldest SQLite 3 a supported Linux server is likely to run. It uses schema format 1, which current SQLite no longer writes, and a rollback journal. The tests check that the reader opens and copies it unchanged.

It holds one table, `items(id INTEGER PRIMARY KEY, name TEXT NOT NULL)`, with 100 rows named `item 1` to `item 100`.

It was created with the `sqlite3` 3.7.17 shell of the `centos:7` image:

```sh
docker run --rm --user "$(id -u):$(id -g)" -v "$PWD:/out" centos:7 sh -c '
  cd /out &&
  { echo "PRAGMA legacy_file_format=ON;"
    echo "CREATE TABLE items(id INTEGER PRIMARY KEY, name TEXT NOT NULL);"
    echo "BEGIN;"
    i=1; while [ $i -le 100 ]; do echo "INSERT INTO items(name) VALUES (\"item $i\");"; i=$((i+1)); done
    echo "COMMIT;"
  } | sqlite3 sqlite-3.7.17-schema-format-1.db'
```
