# go-chaos-ant

A text base version of chaos ant in https://www.youtube.com/watch?v=NHmAdSMNJd8.

## Specification

- project: chaos-ant
- Specification
  - 2D board
    - (x,y) position
    - (x,y) represent row position, not line or point
    - Integer position only
    - position color
      - either black or white
      - all position start with white
    - black pos struct
      - map[x]map[y]
      - a position is white if not initialized
  - Ant
    - occupy one position at anytime
    - has facing direction
    - start
      - position (0,0)
      - direction North(0,1)
    - movement rule
      1. turn
         - if current pos is white, turn right
         - if current pos is black, turn left
      2. flip board color
      3. move
  - Directions
    - North (0,1)
    - East (1,0)
    - South (0,-1)
    - West (-1,0)
    - turn right
      - x = x*cos(-90) - y*sin(-90) = x*0 - y*(-1) = y
      - y = x*sin(-90) - y*cos(-90) = x*(-1) + y*0 = -x
    - turn left
      - x = x*cos(90) - y*sin(90) = x*0 - y*1 = -y
      - y = x*sin(90) - y*cos(90) = x*1 + y*0 = x

## Usage

```sh
Usage of go-chaos-ant:
  -s int
        steps (default 10000)
  -v    verbose
```

## Run

```sh
go run .
```
