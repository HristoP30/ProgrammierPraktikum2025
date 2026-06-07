import pytest
import math


def test_addition():
    assert 1 + 1 == 2


# A3
@pytest.mark.xfail
def test_sqrt():
    assert math.sqrt(10) ** 2 == pytest.approx(10)


def test_sqrt_negative_raises():
    with pytest.raises(ValueError):
        math.sqrt(-1)


def test_failure1():
    print("lots\nof\nstuff")
    assert False


def test_failure2():
    print("still\nmore\nstuff")
    assert False