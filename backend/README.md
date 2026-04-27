# Board Game Shelf API

![badge0](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)
![badge1](https://img.shields.io/badge/Echo-4-007D9C)

## Overview
A RESTful API for managing a board game collection and tracking gameplay statistics.

## Tech Stack
- Go 1.22
- Echo v4

## Getting Started
1. `go mod download`
2. `go run .`

## API Reference
| Method | Path | Description |
| --- | --- | --- |
| GET | /games | List all games |
| POST | /games | Add a new game |
| GET | /games/:id | Get game details |
| PUT | /games/:id | Update game stats |
| DELETE | /games/:id | Remove game |
| GET | /analytics | Get collection summary |

## Author
Built by [@Edx0n](https://github.com/Edx0n)