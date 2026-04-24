# A2
with open("encoding/datei1", mode="rt") as f:
    content = f.read()
print(content)

# mode="rb"
with open("encoding/datei1", mode="rb") as f:
    content = f.read()
print(content)


# A3
with open("encoding/datei1", mode="rt", encoding="utf_8") as f:
    content = f.read()
print(content)


# A4 - A8
filenames = [f"encoding/datei{i+1}" for i in range(4)]
encodings = ['utf8', 'cp500', 'iso-8859-1', 'iso-8859-9', 'EBCDIC-CP-BE']

for filename in filenames:
    for enc in encodings:
        with open(filename, mode="rt", encoding=enc, errors="replace") as f:
            content = f.read()
            print(f"File: {filename} | Encoding: {enc} | Content: {content}")


# A9
filenames = [f"encoding/datei{i+1}" for i in range(4)]
encodings = ['utf8', 'cp500', 'iso-8859-1', 'iso-8859-9', 'EBCDIC-CP-BE']

for filename in filenames:
    for enc in encodings:
        with open(filename, mode="rb") as f:
            content = f.read().decode(enc, errors="replace")
            print(f"File: {filename} | Encoding: {enc} | Content: {content}")