#A1: Der Dateiname lautet IDE-First-Steps.py


#A2: Syntaxfehler in get_permutations korrigiert 
def get_permutations(string, i=0):
    res = []

    if i == len(string):
        res.append(string)

    for j in range(i, len(string)):
        chars = list(string)
        chars[i], chars[j] = chars[j], chars[i]
        res.extend(get_permutations("".join(chars), i + 1));
    return res

# A3: Die Permutationen von FUB ausdrucken
print("A3")
result = get_permutations("FUB") 
print(result)

#A4: Drucke die Permutationen von FUB mit HelloWorld
print("\nA4")
result = get_permutations("FUB") 
print(result, end="\nHelloWorld\n")