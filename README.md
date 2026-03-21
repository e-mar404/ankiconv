# Ankiconv

I want to be able to write down markdown notes and then create import files for
anki, so this repo will be me exploring how to do that.

Currently I am thinking of the following flow:

```
md notes -> ankiconv -> output import.txt (in wtv format that anki expects) ->
import that file to anki
```

I want the following markdown to be converted into a file that anki can read.

```markdown
+++
deck: "dekc-name"
tags: ["tags", "to-use"]
+++

# optional-tags
1. Question
A: answer

2. Question 
A: 
    - multi
    - line
    - answer
```

I will be using goldmark go library to read in the mark down and to add my
custom markdown element `A:` to take in the answer for the cart.
