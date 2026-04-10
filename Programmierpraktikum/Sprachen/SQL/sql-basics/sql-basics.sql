-- A1
CREATE TABLE dogs (
    DogID   INT,
    DogName TEXT,
    Gender  TEXT,
    Age     INT
);

-- A2
ALTER TABLE dogs
    ADD COLUMN Owner TEXT;

-- A3
ALTER TABLE dogs
    RENAME COLUMN Age TO DogAge;

-- A4
ALTER TABLE dogs
    DROP COLUMN Owner;

-- A5
DROP TABLE dogs;

-- A6
CREATE TABLE dogs (
    DogID   INT PRIMARY KEY,
    DogName TEXT NOT NULL,
    Gender  TEXT,
    Age     INT
);

-- A7
INSERT INTO dogs (DogID, DogName, Gender, Age) VALUES
(1, 'Oscar', 'Male', 3),
(2, 'Luna', 'Female', 5),
(3, 'Jare', 'Male', 7),
(4, 'Bella', 'Female', 2),
(5, 'Rocky', 'Male', 4);

-- A8
SELECT DogName, Age FROM dogs;

-- A9
SELECT * FROM dogs;

-- A10
SELECT DogName, Age 
FROM dogs
WHERE Age = 7 OR Age = 5;

-- A11
DELETE FROM dogs WHERE DogID = 1;

-- A12
DELETE FROM dogs WHERE DogID != 3;