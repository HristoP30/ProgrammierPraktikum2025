import unittest
import math


# A1
class TestAddition(unittest.TestCase):
    def test_addition(self):
        self.assertEqual(1 + 1, 2)


# A2&3&4
class TestSquareRoot(unittest.TestCase):
    def test_sqrt(self):
        self.assertAlmostEqual(math.sqrt(10) ** 2, 10)
    # A5
    def test_sqrt_negative_raises(self):
        with self.assertRaises(ValueError):
            math.sqrt(-1)