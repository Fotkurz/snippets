
def contains_vowel(value: str) -> bool:
    vowels = ['a', 'e', 'i', 'o', 'u']
    count = 0

    for c in value:
        if count == 3:
            return True
        if c in vowels:
            count += 1
    return False


def contains_double(value: str) -> bool:
    is_double = value[0]
    for i in range(len(value)):
        pass


def is_nice(value: str) -> bool:
    value = value.lower()
    is_nice = []
    rule1 = contains_vowel(value)

    if False in is_nice:
        return False
    return True


def logic(input):
    for c in input:


def execute(input):
    print("\n=====================================================")
    print('--- Day 5: Doesnt He Have Intern-Elves For This? ---')
    print('How many strings are nice?')
    return logic(input)
