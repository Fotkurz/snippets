import unittest
from aoc2015d05p01 import execute, contains_vowel


class TestAoc201505P01(unittest.TestCase):

    def test_contains_vowel(self):
        res = contains_vowel('jchzalrnumimnmhp')
        assert res == True

    def test_example001(self):
        res = execute('ugknbfddgicrmopn')
        self.assertEqual('nice', res)

    def test_for_real(self):
        res = execute('jchzalrnumimnmhp')
        self.assertEqual('naughty', res)


if __name__ == '__main__':
    unittest.main()

