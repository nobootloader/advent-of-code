

inputs = []
outputs = []
lines = []
paths = []
def findNext(index):
    next = []
    output = outputs[index]
    output = output.split()
   
    for out_index, o in enumerate(output):
        if o == 'out':
            paths.append(o)
        for j, input in enumerate(inputs):
            if o in input:
                next.append(input)
    return next

with open('input.txt') as file:
    for line in file:
        lines.append(line)
        line = line.split(":")
        inputs.append(line[0])
        outputs.append(line[1])

for i, input in enumerate(inputs):
    if 'you' in input:
        next = findNext(i)
        print(next)