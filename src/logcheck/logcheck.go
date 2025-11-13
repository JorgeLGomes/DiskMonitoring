/**
 * @package main
 * @file readLogfile.go
 * @brief Command-line utility for reading, filtering, and analyzing log files.
 *
 * This tool supports filtering logs by type, file system path, time lag,
 * and displaying the last N occurrences. It's designed to handle structured
 * log lines with a timestamp, type, and path.
 *
 * @author Jorge Gomes
 * @date Created: November 13, 2025
 * @version 1.0.0
 *
 * Change History:
 * -----------------------------------------------------------------------------
 * Date        | Version | Author       | Description
 * -----------------------------------------------------------------------------
 * 2025-11-13  | 1.0.0   | Jorge Gomes  | Initial structure definition and usage guide.
 * -----------------------------------------------------------------------------
 */
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"regexp"
)

// defaultLogFilePath is the name of the file we will create and read if no file name is provided.
const defaultLogFilePath = "sample.log"

// printUsage displays the detailed help guide and examples for the program.
func printUsage() {
	fmt.Println("\n------------------------------------------------------------------------------------------------------")
	fmt.Println("Usage: readLogfile <log_file_name> [OPTIONS]")
	fmt.Println("------------------------------------------------------------------------------------------------------")
	fmt.Println("A log file reader supporting filtering, tailing, and time-based lag analysis.")
	fmt.Println("\nARGUMENTS:")
	fmt.Println("  <log_file_name>  The path to the log file to be processed (e.g., access.log).")

	fmt.Println("\nOPTIONS:")
	fmt.Println("  -t, --type_filter <STRING>  Filter logs by a specific type (e.g., 'ERROR', 'WARN', 'INFO').")
	fmt.Println("  -t, --type_filter <STRING>  Filter logs by a specific file system (e.g., '/', '/var', '/home').")
	fmt.Println("  -n, --last_occurrency <INT> Display only the last N matching log lines.")
	fmt.Println("  -l, --lag_occurrency <INT>  Display only lines logged within the last N minutes.")
	fmt.Println("  -o, --option                Display type_filter options in log file.")
	fmt.Println("  -h, --help                  Show this usage guide.")

	fmt.Println("\nEXAMPLES:")
	fmt.Println("1. Display all logs in file:")
	fmt.Println("   readLogfile server.log")
	fmt.Println("\n2. Filter by ERROR and show only the last 10 occurrences:")
	fmt.Println("   readLogfile server.log -t WARN -n 10")
	fmt.Println("\n3. Filter by WARNING or CRITICAL logged in the last 60 minutes")
	fmt.Println("   readLogfile server.log --type_filter WARN,CRITICAL -l 60")
	fmt.Println("\n4. Display filters options in log file")
	fmt.Println("   readLogfile server.log -o")
	fmt.Println("------------------------------------------------------------------------------------------------------\n")
}

// readLogFile demonstrates how to read a file line by line using bufio.Scanner.
// It accepts a 'logType' string to filter the output.
func readLogFile(filePath string, filterString string, LastNLine int, Last bool, lagHour int) error {

	storeLine := []string{}
	storeLineNumber := []int{}
	//  Define the target offset (-3 hours)
	// time.FixedZone creates a time zone (location) that is always at that offset.
	//targetOffset := -3 * 60 * 60 // -3 hours in seconds
	//targetLocation := time.FixedZone("-0300", targetOffset)

	//lag := int64(lagHour*3600 - targetOffset)
	lag := int64(lagHour * 60)
	const dateLayout = "2006-01-02 15:04:05 -0700"

	// 1. Determine the filter string(s) and set up the header output
	var filters []string
	if filterString != "" {
		// Split the logType string by comma and create the bracketed filter strings
		rawFilters := strings.Split(filterString, ",")
		for _, filter := range rawFilters {
			filter = strings.TrimSpace(filter)
			if filter != "" {
				// Convert to uppercase and wrap in brackets: [WARN]
				filters = append(filters, "["+filter+"]")
			}
		}

		fmt.Printf("\n---------------------------------------------------------------\n")
		fmt.Printf("--- Reading log file: %s (Showing only lines matching %s) ---\n", filePath, filters)
		fmt.Printf("---------------------------------------------------------------\n")
	} else {
		fmt.Printf("\n---------------------------------------------------------------\n")
		fmt.Printf("--- Reading log file: %s (Showing all lines with line numbers) ---\n", filePath)
		fmt.Printf("---------------------------------------------------------------\n")
	}

	if filterString != "" && !Last {
		fmt.Printf("\n---------------------------------------------------------------\n")
		fmt.Printf("--- Reading log file: %s (Showing only lines matching %s) ---\n", filePath, filters)
		fmt.Printf("---------------------------------------------------------------\n")
	} else if filterString == "" && Last {
		fmt.Printf("\n---------------------------------------------------------------\n")
		fmt.Printf("--- Reading log file: %s  ---\n", filePath)
		fmt.Printf("---------------------------------------------------------------\n")
	} else {
		fmt.Printf("\n---------------------------------------------------------------\n")
		fmt.Printf("--- Reading log file: %s (Showing all lines with line numbers) ---\n", filePath)
		fmt.Printf("---------------------------------------------------------------\n")
	}

	// 2. Open the file.
	file, err := os.Open(filePath)
	if err != nil {
		// Return error if file doesn't exist or cannot be opened.
		return fmt.Errorf("failed to open file %s: %w", filePath, err)
	}
	// 3. Defer closing the file until the function exits.
	defer file.Close()

	// 4. Create a new Scanner for the file.
	scanner := bufio.NewScanner(file)
	lineNumber := 1
	matchedLines := 0

	// 5. Iterate over the lines.
	for scanner.Scan() {
		line := scanner.Text()
		switch len(filters) {
		case 0:
			// If no filter is set, print the line with the line number.
			storeLine = append(storeLine, line)
			storeLineNumber = append(storeLineNumber, lineNumber)
			matchedLines++
		case 1:
			if strings.Contains(line, filters[0]) {
				storeLine = append(storeLine, line)
				storeLineNumber = append(storeLineNumber, lineNumber)
				matchedLines++
			}
		case 2:
			if strings.Contains(line, filters[0]) && strings.Contains(line, filters[1]) {
				storeLine = append(storeLine, line)
				storeLineNumber = append(storeLineNumber, lineNumber)
				matchedLines++
			}
		}
		lineNumber++
	}

	// 6. Check for any errors that occurred during scanning (e.g., I/O errors).
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error while reading file: %w", err)
	}

	// 7. Print summary and handle tail/lag options
	if filterString != "" {
		// Handle -n and -l options that require processing the stored lines

		// --- Handle Last N Lines (-n) ---
		if LastNLine > 0 {
			if matchedLines < LastNLine {
				LastNLine = matchedLines
			}
			NPrint := 0
			// Start index is calculated to show only the last N lines
			startIndex := matchedLines - LastNLine

			fmt.Printf("--- Last %d matching occurrences for %s ---\n", LastNLine, filters)
			for i := startIndex; i < matchedLines; i++ {
				fmt.Printf("Line %d: %s \n", storeLineNumber[i], storeLine[i])
				NPrint++
			}
			fmt.Printf("--- Summary: Printed %d lines. ---\n", NPrint)
			fmt.Printf("---------------------------------------------------------------\n\n")
		}
		// --- Handle Lag Time (-l) ---
		if lagHour > 0 {
			NPrint := 0
			fmt.Printf("--- Matching occurrences for %s in the last %d minutes ---\n", filters, lagHour)

			for i := 0; i < matchedLines; i++ {

				currentTime := time.Now()
				splitLogDate := strings.Split(storeLine[i], " ")

				// Ensure the log line has at least a date and time field
				if len(splitLogDate) < 2 {
					fmt.Printf("Warning: Skipping malformed log line (missing timestamp).\n")
					continue
				}
				logDateMerge := splitLogDate[0] + " " + splitLogDate[1] + " " + splitLogDate[2]

				// Use the correct layout for YYYY-MM-DD HH:MM:SS
				logDate, err := time.Parse(dateLayout, logDateMerge)
				if err != nil {
					// Handle error, e.g., the string format didn't match
					fmt.Println("Error parsing time:", err)
				}
				//newTime := logDate.In(targetLocation)
				// Calculate the absolute difference between now and the log time
				duration := currentTime.Sub(logDate)
				// Check if the duration is less than or equal to the specified lag time (in seconds)
				if int64(duration.Seconds()) <= lag {
					fmt.Printf("Line %d: %s \n", storeLineNumber[i], storeLine[i])
					NPrint++
				}

			}
			fmt.Printf("--- Summary: Printed %d occurrences in the last %d minutes. ---\n", NPrint, lagHour)
			fmt.Printf("---------------------------------------------------------------\n\n")
		}

		if !Last {
			if matchedLines < LastNLine {
				LastNLine = matchedLines
			}
			NPrint := 0
			// Start index is calculated to show only the last N lines
			startIndex := 1

			fmt.Printf("--- Matching occurrences for %s ---\n", filters)
			for i := startIndex; i < matchedLines; i++ {
				fmt.Printf("Line %d: %s \n", storeLineNumber[i], storeLine[i])
				NPrint++
			}
			fmt.Printf("--- Summary: Printed %d lines. ---\n", NPrint)
			fmt.Printf("---------------------------------------------------------------\n\n")
		}
	} else if filterString == "" && Last {
		// Summary
		fmt.Printf("--- Summary: Read %d lines in total. ---\n", lineNumber-1)
		fmt.Printf("---------------------------------------------------------------\n")
		// --- Handle Last N Lines (-n) ---
		if LastNLine > 0 {
			if matchedLines < LastNLine {
				LastNLine = matchedLines
			}
			NPrint := 0
			// Start index is calculated to show only the last N lines
			startIndex := matchedLines - LastNLine

			fmt.Printf("--- Last %d matching occurrences ---\n", LastNLine)
			for i := startIndex; i < matchedLines; i++ {
				fmt.Printf("Line %d: %s \n", storeLineNumber[i], storeLine[i])
				NPrint++
			}
			fmt.Printf("--- Summary: Printed %d lines. ---\n", NPrint)
			fmt.Printf("---------------------------------------------------------------\n\n")
		}
		// --- Handle Lag Time (-l) ---
		if lagHour > 0 {
			NPrint := 0
			fmt.Printf("--- Matching occurrences for last %d hours ---\n", lagHour)

			for i := 0; i < matchedLines; i++ {

				currentTime := time.Now()
				splitLogDate := strings.Split(storeLine[i], " ")

				// Ensure the log line has at least a date and time field
				if len(splitLogDate) < 2 {
					fmt.Printf("Warning: Skipping malformed log line (missing timestamp).\n")
					continue
				}
				logDateMerge := splitLogDate[0] + " " + splitLogDate[1]

				// Use the correct layout for YYYY-MM-DD HH:MM:SS
				logDate, err := time.Parse("2006-01-02 15:04:05", logDateMerge)
				if err != nil {
					fmt.Printf("Error parsing date on line %d (%s): %v\n", storeLineNumber[i], logDateMerge, err)
					continue // Skip to the next line in the log file
				}

				// Calculate the absolute difference between now and the log time
				duration := currentTime.Sub(logDate)

				// Check if the duration is less than or equal to the specified lag time (in seconds)
				if int64(duration.Seconds()) <= lag {
					fmt.Printf("Line %d: %s \n", storeLineNumber[i], storeLine[i])
					NPrint++
				}
			}
			fmt.Printf("--- Summary: Printed %d occurrences in the last %d hours. ---\n", NPrint, lagHour)
			fmt.Printf("---------------------------------------------------------------\n\n")
		}

	} else {
		// Summary for no filtering
		if !Last {
			NPrint := 1
			// Start index is calculated to show only the last N lines
			startIndex := 1

			fmt.Printf("--- Matching occurrences for %s ---\n", filters)
			for i := startIndex; i < matchedLines; i++ {
				fmt.Printf("Line %d: %s \n", storeLineNumber[i], storeLine[i])
				NPrint++
			}
			fmt.Printf("--- Summary: Printed %d lines. ---\n", NPrint)
			fmt.Printf("---------------------------------------------------------------\n\n")
		}
	}
	return nil
}

// readLogFile demonstrates how to read a file line by line using bufio.Scanner.
// It accepts a 'logType' string to filter the output.
func readLogFile2(filePath string) error {
    // 1. Map to store unique strings found across all lines
    uniqueStrings := make(map[string]struct{})

    // Regular expression compiled once
    re := regexp.MustCompile(`\[([^\]]+)\]`)

    // 2. Open the file.
    file, err := os.Open(filePath)
    if err != nil {
        return fmt.Errorf("failed to open file %s: %w", filePath, err)
    }
    // 3. Defer closing the file until the function exits.
    defer file.Close()

    // 4. Create a new Scanner for the file.
    scanner := bufio.NewScanner(file)

    // 5. Iterate through the file line by line
    for scanner.Scan() {
        line := scanner.Text() // Get the current line as a string

        // Apply regex to the current line string
        matches := re.FindAllStringSubmatch(line, -1)

        for _, match := range matches {
            // Check if a capturing group was found
            if len(match) > 1 {
                // match[1] holds the captured content (the string between [])
                uniqueStrings[match[1]] = struct{}{}
            }
        }
    }

    // Handle any potential error that occurred during scanning (e.g., I/O error)
    if err := scanner.Err(); err != nil {
        return fmt.Errorf("error reading file %s: %w", filePath, err)
    }

    // 6. Print the unique results
    fmt.Println("Available options to filter:")
    for str := range uniqueStrings {
        fmt.Println(str)
    }

    return nil
}
func main() {
	// Initialize all variables at the beginning of main() scope
	logFileName := defaultLogFilePath
	logTypeFilter := ""
	Last := false
	LastNLine := 0
	lagTime := 0

	// Handle command line arguments
	if len(os.Args) == 1 {
		printUsage()
		os.Exit(1)
	}

	// Check for explicit help request first (requires at least one arg, which is the filename)
	if len(os.Args) > 1 && (os.Args[1] == "-h" || os.Args[1] == "--help") {
		printUsage()
		os.Exit(0)
	}

	// First argument MUST be the log file name
	logFileName = os.Args[1]
        if  len(os.Args) > 1 && (os.Args[2] == "-o" || os.Args[2] == "--options") {
		// Execute the log reading function
		if err := readLogFile2(logFileName); err != nil {
			// Exit with status 1 if the file reading fails (e.g., file not found).
			fmt.Println("Error reading log file:", err)
			os.Exit(1)
	        }
		os.Exit(0)
	}
	// Process optional flags starting from the second argument
	// We use an increment of 2 because flags are usually KEY VALUE pairs (e.g., -t ERROR)
	for argIndex := 2; argIndex < len(os.Args); argIndex += 2 {

		// Ensure there is a value following the flag
		if argIndex+1 > len(os.Args) {
			fmt.Printf("Error: Flag '%s' requires a value.\n", os.Args[argIndex])
			printUsage()
			os.Exit(1)
		}

		flag := strings.ToLower(os.Args[argIndex])
		value := os.Args[argIndex+1]
		switch flag {
		case "--type_filter", "-t":
			logTypeFilter = value
		case "--last_occurrency", "-n":
			var err error
			LastNLine, err = strconv.Atoi(value)
			if err != nil {
				fmt.Printf("Error: The value for '%s' must be an integer. Got '%s'.\n", flag, value)
				printUsage()
				os.Exit(1)
			}
			Last = true
		case "--lag_occurrency", "-l":
			var err error
			lagTime, err = strconv.Atoi(value)
			if err != nil {
				fmt.Printf("Error: The value for '%s' must be an integer (hours). Got '%s'.\n", flag, value)
				printUsage()
				os.Exit(1)
			}
			Last = true
		default:
			fmt.Printf("Error: Unknown or unsupported flag '%s'.\n", os.Args[argIndex])
			printUsage()
			os.Exit(1)
		}

	} // end for loop

	// Execute the log reading function
	if err := readLogFile(logFileName, logTypeFilter, LastNLine, Last, lagTime); err != nil {
		// Exit with status 1 if the file reading fails (e.g., file not found).
		fmt.Println("Error reading log file:", err)
		os.Exit(1)
	}
}

