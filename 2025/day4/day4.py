import os

main_path = os.path.dirname(__file__)
file_path = os.path.join(main_path, 'input.txt')

with open(file_path) as f:
    for i, line in enumerate(f):
        for j, char in enumerate(line):


def checkAdjacent():
    directions = [
    (0, -1),  # Up
    (0,  1),  # Down
    (1,  0),  # Right
    (-1, 0),  # Left
    (1, -1),  # Up-right
    (-1, -1), # Up-left
    (1,  1),  # Down-right
    (-1, 1),  # Down-left
    ]
    for direction