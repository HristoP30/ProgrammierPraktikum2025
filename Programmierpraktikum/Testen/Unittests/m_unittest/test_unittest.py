import unittest
import math


# A1
class TestAddition(unittest.TestCase):
    def test_addition(self):
        self.assertEqual(1 + 1, 2)


# A2&3
class TestSquareRoot(unittest.TestCase):
    @unittest.expectedFailure
    def test_sqrt(self):
        self.assertEqual(math.sqrt(10) ** 2, 10)