package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

// This is the main function where our program starts.
func main() {
	// 1. Open the input file we created.
	inputFile, err := os.Open("couples.csv")
	if err != nil {
		// If the file can't be opened, print an error and stop.
		fmt.Println("Error opening input file:", err)
		return
	}
	// This makes sure the file is closed when the function finishes.
	defer inputFile.Close()

	// 2. Read all the data from the CSV file.
	csvReader := csv.NewReader(inputFile)
	allCouplesData, err := csvReader.ReadAll()
	if err != nil {
		fmt.Println("Error reading CSV data:", err)
		return
	}

	// 3. Create a new file for our results.
	outputFile, err := os.Create("results.csv")
	if err != nil {
		fmt.Println("Error creating output file:", err)
		return
	}
	defer outputFile.Close()

	// 4. Create a CSV writer to write data to the new file.
	csvWriter := csv.NewWriter(outputFile)

	// 5. Process each couple (each row) one by one.
	for i, row := range allCouplesData {
		// The first row (i=0) is the header, so we just write it and skip to the next row.
		if i == 0 {
			// Add new columns to the header.
			newHeader := append(row, "CompatibilityScore", "Summary")
			csvWriter.Write(newHeader)
			continue // Go to the next loop iteration.
		}

		// Get the names from the row.
		person1Name := row[0]
		person2Name := row[3]

		// --- Simple Compatibility Logic ---
		// Let's create a score out of 100.
		// We'll base it on the difference in the length of their names.
		// This is a very simple logic just for learning!
		score := 100
		nameLengthDifference := len(person1Name) - len(person2Name)
		if nameLengthDifference < 0 {
			nameLengthDifference = -nameLengthDifference // Make it a positive number
		}
		score = score - (nameLengthDifference * 10) // Subtract 10 points for each letter of difference.
		if score < 0 {
			score = 0 // Score can't be negative.
		}

		// Create a simple summary message.
		var summary string
		if score > 70 {
			summary = "Good match!"
		} else {
			summary = "Could be a challenge."
		}
		// --- End of Logic ---

		// Add the score and summary to the original row data.
		// We need to convert the integer score to a string to save it in the CSV.
		scoreStr := strconv.Itoa(score)
		newRow := append(row, scoreStr, summary)

		// Write the new row to our results.csv file.
		csvWriter.Write(newRow)
	}

	// This final "Flush" makes sure all data is written to the file.
	csvWriter.Flush()

	// Print a success message to the console.
	fmt.Println("Successfully processed couples! Check results.csv")
}


//  api call for kundli
// -"encoding/csv"  - pdhna hai 
// http client call
// respone ko leke aayo 
// dto s
// json data
// s3 