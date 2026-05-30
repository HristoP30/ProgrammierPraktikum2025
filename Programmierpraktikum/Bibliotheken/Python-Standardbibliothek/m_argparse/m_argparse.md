# m_argparse

## Korrekte Aufrufe

**Aufruf 1:** alle langen Flags, mehrere Dateien

```
$ python argparsetest.py --config myconfig.cfg --maxdepth 3 --batch a.txt b.txt c.txt

Namespace(config='myconfig.cfg', maxdepth=3, batch=['a.txt', 'b.txt', 'c.txt'])
```

**Aufruf 2:** kurze Flags `-c` und `-b`, Alias `--depth` statt `--maxdepth`, eine Datei

```
$ python argparsetest.py -c foo.conf --depth 5 -b file1.txt

Namespace(config='foo.conf', maxdepth=5, batch=['file1.txt'])
```

## Unzulässige Aufrufe

**Aufruf 3:** `--batch` ohne Dateinamen (nargs='+' erfordert mindestens eine Datei)

```
$ python argparsetest.py --config myconfig.cfg --batch

usage: argparsetest.py [-h] [--config configfile] [--maxdepth N] [--batch file [file ...]]
argparsetest.py: error: argument --batch/-b: expected at least one argument
```

**Aufruf 4:** `--maxdepth` mit einem Nicht-Integer-Wert

```
$ python argparsetest.py -b report.txt --maxdepth abc

usage: argparsetest.py [-h] [--config configfile] [--maxdepth N] [--batch file [file ...]]
argparsetest.py: error: argument --maxdepth/--depth/-m/-d: invalid int value: 'abc'
```