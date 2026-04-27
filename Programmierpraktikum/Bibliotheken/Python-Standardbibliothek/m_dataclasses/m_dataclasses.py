# A1 & A8
from dataclasses import dataclass

@dataclass(order=True)
class Book:
    title: str
    authors: list[str]
    year: int
    isbn: str
    language: str = "en"


# A2
book1 = Book(
        title = "Learning Python",
        authors = ["Mark Lutz"],
        year = 2013,
        isbn = "978-1449355739"
    )

book2 = Book(
        title = "Head First Python",
        authors = ["Paul Barry"],
        year = 2023,
        isbn = "978-1492051299"
    )

book3 = Book(
        title = "Python Crash Course",
        authors = ["Eric Matthes"],
        year = 2023,
        isbn = "978-3864909894"
    )

shelf: list[Book] = [book1, book2, book3]


# A3
print("Titel eines Buches:", shelf[0].title)


# A4
print("\nUnsortiert")
for book in shelf:
    print("Title: ", book.title)

shelf.sort()

print("\nSortiert")
for book in shelf:
    print("Title: ", book.title)


# A5
print("\nJahr vor Aenderung")
for book in shelf:
    print("Title: ", book.title)
    print("Year: ", book.year)

shelf[0].year = 2024

print("\nJahr nach Aenderung")
for book in shelf:
    print("Title: ", book.title)
    print("Year: ", book.year)


# A6
@dataclass(frozen=True)
class ArchiveBook:
    title: str
    authors: list[str]
    year: int
    isbn: str

archive_book = ArchiveBook(
    title=book2.title, 
    authors=book2.authors, 
    year=book2.year, 
    isbn=book2.isbn
)


# A7
print("\nVersuche frozen Buch zu aendern")
try:
    archive_book.year = 2026
except Exception as e:
    print("Error: ", e)


# A9
book_de = Book(
    title="Python für Dummies",
    authors=[" Johannes C. Hofmeister", "Horst Schneider"],
    year=2020,
    isbn="978-3527714148",
    language="de"
)

print("\nDeutsch Buch")
print("Titel:   ", book_de.title)
print("Sprache: ", book_de.language)


# A10
print("\nInvalid Type")

invalid_book = Book(
    title="Head First Python",
    authors=["Paul Barry"],
    year=2023,
    isbn="978-1492051299"
)

invalid_book.year = "Zweitausendzwanzig"

print(invalid_book)