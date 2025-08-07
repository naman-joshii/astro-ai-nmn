# Couples Compatibility Calculator

A simple Go program that processes couples data from a CSV file and calculates compatibility scores based on name length differences.

## Features

- Reads couples data from `couples.csv`
- Calculates compatibility scores (0-100) based on name length differences
- Generates summaries for each couple
- Outputs results to `results.csv`

## How it works

The program uses a simple algorithm:
- Starts with a base score of 100
- Subtracts 10 points for each letter difference in name lengths
- Provides a summary: "Good match!" for scores > 70, "Could be a challenge." for lower scores

## Usage

1. Ensure you have a `couples.csv` file with the following format:
   ```
   Person1Name,Person1Age,Person1City,Person2Name,Person2Age,Person2City
   John,25,New York,Jane,23,Boston
   ```

2. Run the program:
   ```bash
   go run main.go
   ```

3. Check the results in `results.csv`

## Requirements

- Go 1.16 or higher

## Files

- `main.go` - Main program file
- `couples.csv` - Input data file
- `results.csv` - Output file with compatibility scores
