package main

import (
	"fmt"
	"io"
	"math/big"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/WerIstLuka/llg"
)

var version string = "2.3.0"

func help(){
	fmt.Println(`Convert any base to any other
Usage:
	int [Options] [Integers]
Options:
	-b  add binary prefix to all integers
	-x  add hexadecimal prefix to all integers
	-o  add octal prefix to all integers
	-Bx where x is the base of the integers
	-Ox set the output to any base, also works with b, x and o
	-l  use the same characters for bases below and above 36
	-ax aligns output, X is an integer and aligns to the next highest multiple
	-s  split output at multiples of the alignment, requires -ax
	-w  set desired output width, errors when things don't fit
	-h  show this Help text`)
	os.Exit(0)
}

func getArguments() ([]string, []string) {
	var options []string = make([]string, 0, 5)
	var numbers []string = make([]string, 0, 255)
	//read input from pipe if it exists
	if llg.HasPipe() {
		bytes, _ := io.ReadAll(os.Stdin)
		lines := strings.Split((string(bytes)), "\n")
		for i:=0; i<len(lines); i++ {
			line := strings.Split(lines[i], " ")
			for j:=0; j<len(line); j++ {
				if len(line[j]) == 0 {
					continue
				}
				if line[j][0] == '-' {
					options = append(options, strings.TrimSpace(line[j]))
				} else {
					numbers = append(numbers, strings.TrimSpace(line[j]))
				}
			}
		}
	}
	//get arguments
	for i:=1; i<len(os.Args); i++ {
		if os.Args[i][0] == '-' {
			options = append(options, os.Args[i])
		} else {
			numbers = append(numbers, os.Args[i])
		}
	}
	if len(options) == 0 && len(numbers) == 0 {
		help()
	}
	return options, numbers
}

func getInt(str string, index uint8) int64 {
	if index != 0 && str[0] != '0' && str[0] != '-' { return 0 }
	var char byte = str[index]
	switch char{
		case 'b':
			return 2
		case 'o':
			return 8
		case 'x':
			return 16
		default:
			return 0
	}
}

func getBase(option string) int64 {
	var base int64
	var isValid bool = true
	for i:=0; i<len(option); i++ {
		if !strings.Contains("0123456789", string(option[i])) {
			isValid = false
		}
	}
	if isValid {
		base, _ = strconv.ParseInt(option, 10, 64)
	} else {
		if len(option) != 1 {
			base = 0
		} else {
			base = getInt(option, 0)
		}
	}
	if base == 0 || base > 62 {
		llg.PrintError("Invalid base:", option)
	}
	return base
}

func checkAlign(opt string, align *int, splitGotInt *bool) bool {
	var alignment int64 = 0
	if opt[:2] == "-a" {
		alignment, _ = strconv.ParseInt(opt[2:], 0, 32)
	} else if len(opt) >= 7 && opt[:7] == "--align" {
		alignment, _ = strconv.ParseInt(opt[7:], 0, 32)
	} else { return false }
	if *align != 0 {
		llg.PrintError("Align was given more than once")
	}
	if alignment == 0 {
		*align = 1
	} else {
		if alignment < 0 {
			llg.PrintError("Align can't be less than 0")
		}
		*splitGotInt = true
		*align = int(alignment)
	}
	return true
}

func checkWidth(opt string, width *int) bool {
	var foundWidth int64 = 0
	if opt[:2] == "-w" {
		foundWidth, _ = strconv.ParseInt(opt[2:], 0, 32)
	} else if len(opt) >= 7 && opt[:7] == "--width" {
		foundWidth, _ = strconv.ParseInt(opt[7:], 0, 32)
	} else { return false }
	if *width != 0 {
		llg.PrintError("Width was given more than once")
	}
	if foundWidth <= 0 {
		llg.PrintError("Width can't be 0 or less")
	}
	*width = int(foundWidth)
	return true
}

func parser(options []string) (int, int64, bool, int, bool, int) {
	var gotInputBase bool = false
	var gotOutputBase bool = false
	var inputBase int64 = 0
	var outputBase int64 = 0
	var forceLong bool = false
	var align int = 0
	var split bool = false
	var splitGotInt bool = false
	var width int = 0
	for i:=0; i<len(options); i++ {
		option := options[i]
		if len(option) < 2 {
			llg.PrintError("Invalid option:", option)
		}
		if checkAlign(option, &align, &splitGotInt) { continue }
		if checkWidth(option, &width) { continue }
		if gotInputBase && slices.Contains([]byte{'B', 'b', 'o', 'x'}, option[1]) {
			llg.PrintError("Input base was given more than once")
		} else if gotOutputBase && option[1] == 'O' {
			llg.PrintError("Output base was given more than once")
		} else if len(option) == 2 && slices.Contains([]byte{'b', 'o', 'x'}, option[1]) {
			inputBase = getInt(option, 1)
			gotInputBase = true
		} else if option == "-h" || option == "--help" {
			help()
		} else if option == "-v" || option == "--version" {
			fmt.Println(version)
			os.Exit(0)
		} else if option == "-l" || option == "--long" {
			forceLong = true
		} else if option == "-s" || option == "--split" {
			split = true
		} else if slices.Contains([]byte{'B', 'O'}, option[1]) == false {
			llg.PrintError("Invalid option:", option)
		} else if len(option) < 3 {
			llg.PrintError("Too few arguments:", option)
		} else if option[1] == 'B' {
			inputBase = getBase(option[2:len(option)])
			gotInputBase = true
		} else if option[1] == 'O' {
			outputBase = getBase(option[2:len(option)])
			gotOutputBase = true
		}
	}
	if gotInputBase && inputBase <= 1 {
		llg.PrintError("Input base can't be 1 or less")
	} else if gotOutputBase && outputBase <= 1 {
		llg.PrintError("Output base can't be 1 or less")
	}
	if split {
		if !splitGotInt {
			llg.PrintError("Split needs align with an integer")
		}
	}
	return int(inputBase), outputBase, forceLong, align, split, width
}

func searchDigits(longDigits bool, char byte) int {
	if char >= '0' && char <= '9' {
		return int(char - '0')
	}
	if char >= 'A' && char <= 'Z' {
		if longDigits {
			return int(char - 'A' + 36)
		}
		return int(char - 'A' + 10)
	}
	if !longDigits { return -1 }
	if char >= 'a' && char <= 'z' {
		return int(char - 'a' + 10)
		}
	return -1
}

func convertNumbers(num string, inputBase int, outputBase int64, forceLong bool) string {
	if inputBase == 0 && len(num) >= 2 {
		inputBase = int(getInt(num, 1))
		if inputBase != 0 {
			if len(num) == 2 {
				llg.PrintError("No number given:", num)
			}
			num = num[2:len(num)]
		}
	}
	if inputBase == 0 {
		inputBase = 10
	}
	if outputBase == 0 {
		outputBase = 10
	}

	var longDigits bool

	if inputBase <= 35 {
		longDigits = false
	} else {
		longDigits = true
	}
	var index int
	for i:=0; i<len(num); i++ {
		index = searchDigits(longDigits, num[i])
		if index == -1 || forceLong {
			index = searchDigits(true, num[i])
			if index == -1 {
				llg.PrintError("Illegal character:", string(num[i]))
			}
		}
		if index >= inputBase {
			llg.PrintError("Number", num, "is not valid for base", inputBase)
		}
	}

	bigNum := new(big.Int)
	bigNum.SetString(num, inputBase)

	output := bigNum.Text(int(outputBase))
	if outputBase <= 36 && !forceLong {
		return strings.ToUpper(output)
	}
	return output
}

func printSplit(num *string, size int, align *int) {
	var index int = 0
	var chunk int = *align
	for index < size {
		if index + chunk >= size {
			chunk = size - index
		}
		fmt.Print((*num)[index:index + chunk])
		index += chunk
		if index != size {
			fmt.Print(" ")
		}
	}
	fmt.Println()
}

func printAligned(align *int, output *[]string, split *bool, width int) {
	var longest int = llg.MaxStringLength(*output)
	if width != 0 {
		if longest > width {
			llg.PrintError("output can't fit into desired width")
		}
		longest = width
		if *align == 0 { *align = 1 }
		if width % *align != 0 {
			llg.PrintError("Align is not a devisor of Width")
		}
	}
	var outLength int = llg.NextMultipleInt(longest, *align)
	var num string
	var curSize int
	for i:=0; i<len(*output); i++ {
		num = (*output)[i]
		curSize = len(num)
		num = strings.Repeat("0", outLength-curSize) + num
		if !*split {
			fmt.Println(num)
		} else {
			printSplit(&num, len(num), align)
		}
	}
}

func main() {
	llg.GetDebug()
	options, numbers := getArguments()
	inputBase, outputBase, forceLong, align, split, width := parser(options)
	if len(numbers) == 0 {
		fmt.Println("no input")
		os.Exit(0)
	}
	var convertedNumbers []string = make([]string, 0, len(numbers))
	for i:=0; i<len(numbers); i++ {
		convertedNumbers = append(convertedNumbers, convertNumbers(numbers[i], inputBase, outputBase, forceLong))
	}
	if align == 0 && width == 0 {
		for i:=0; i<len(convertedNumbers); i++ {
			fmt.Println(convertedNumbers[i])
		}
		os.Exit(0)
	}
	printAligned(&align, &convertedNumbers, &split, width)
}
