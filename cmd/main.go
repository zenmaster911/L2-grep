package main

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

type flagset struct {
	c bool
	i bool
	n bool
	v bool
	F bool
	N int
	A bool
	B bool
	C bool
}

type ABCCheck struct {
	mp map[int]struct{}
}

func main() {
	fmt.Println("Please enter the source: s for stdin, f for the file")
	var source string
	var path string
	var reader io.Reader
	var referenceString string
	input := make([]string, 0)
	reader = os.Stdin
	var flags flagset
	var mp ABCCheck

	_, err := fmt.Scan(&source)
	if err != nil {
		fmt.Printf(":error occured during data source reading: %v\n", err)
	}

	if source == "f" {
		fmt.Println("Please, enter the file path:")
		_, err = fmt.Scan(&path)
		if err != nil {
			fmt.Printf("error ocured during source path reading: %v\n", err)
			return
		}
		idata, err := os.Open(path)
		if err != nil {
			fmt.Printf("error occured during file opening: %v\n", err)
			return
		}
		reader = idata

	} else if source != "f" && source != "s" {
		fmt.Println("Please, enter the correct source")
		return
	}

	fmt.Println("Please enter the reference phrase or word: ")
	if _, err = fmt.Scan(&referenceString); err != nil {
		fmt.Printf("error occured during reference phrase reading: %v\n", err)
		return
	}

	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		input = append(input, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "error occured during reading: %v\n", err)
		os.Exit(1)
	}

	switch len(os.Args) {
	case 1:
		fmt.Println("no flags were provided")

	default:
		for i := 1; i < len(os.Args); i++ {
			flag := os.Args[i]
			if os.Args[i] == "-A" || os.Args[i] == "-B" || os.Args[i] == "-C" {
				i++
				if i >= len(os.Args) {
					fmt.Printf("this flag: %s requires a number", os.Args[i-1])
					return
				}
				flag += os.Args[i]
			}
			flags.grepFlags(flag)
		}
	}
	fmt.Println(grepFunc(flags, input, referenceString, mp))
}

func (f *flagset) grepFlags(str string) {
	for _, v := range str {
		switch v {
		case 'c': // выводить только то количество строк, что совпадающих с шаблоном (т.е. вместо самих строк — число).		+
			f.c = true
		case 'i': // игнорировать регистр																					+
			f.i = true
		case 'n': // выводить номера строк																					+
			f.n = true
		case 'v': // выводить только те строки, которые не совпадают с шаблоном												+
			f.v = true
		case 'F': // полное совпадение																						+
			f.F = true
		case 'A': // после каждой найденной строки дополнительно вывести N строк после неё (контекст).
			f.A = true
		case 'B': // вывести N строк до каждой найденной строки.
			f.B = true
		case 'C': //вывести N строк контекста вокруг найденной строки (включает и до, и после; эквивалентно -A N -B N).
			f.C = true
		}

		if unicode.IsDigit(v) {
			f.N = f.N*10 + int(v)
		}
	}
}

func grepFunc(f flagset, input []string, referenceString string, mp ABCCheck) []string {
	newSlc := make([]string, 0)
	var searchFunc func(s string) bool
	if !f.F {
		searchFunc = func(s string) bool {
			var re *regexp.Regexp
			refexp := regexp.QuoteMeta(referenceString)
			if f.i {
				re = regexp.MustCompile("(?i)" + refexp)
			} else {
				re = regexp.MustCompile(refexp)
			}
			return re.MatchString(s)
		}
	} else {
		searchFunc = func(s string) bool {
			if f.i {
				return strings.Contains(strings.ToLower(s), strings.ToLower(referenceString))
			} else {
				return strings.Contains(s, referenceString)
			}
		}
	}
	if f.c {
		cnt := 0
		for i, v := range input {
			if f.v {
				if !searchFunc(v) {
					cnt++
					continue
				}
				continue
			}
			if searchFunc(v) {
				switch {
				case f.A:
					mp.ACheck(input, i, f)
				case f.B:
					mp.BCheck(input, i, f)
				case f.C:
					mp.CCheck(input, i, f)
				}
			}
		}
		cnt += len(mp.mp)
		newSlc = append(newSlc, strconv.Itoa(cnt))
		return newSlc
	}

	if f.n {
		for i, v := range input {
			if f.v {
				if !searchFunc(v) {
					newSlc = append(newSlc, strconv.Itoa(i))
					continue
				}
				continue
			}
			if searchFunc(v) {
				switch {
				case f.A:
					mp.ACheck(input, i, f)
				case f.B:
					mp.BCheck(input, i, f)
				case f.C:
					mp.CCheck(input, i, f)
				}
				for key := range mp.mp {
					newSlc = append(newSlc, strconv.Itoa(key))
				}
				slices.Sort(newSlc)
				return newSlc
			}
		}
	}

	for i, v := range input {
		if f.v {
			if !searchFunc(v) {
				newSlc = append(newSlc, v)
				continue
			}
			continue
		}
		switch {
		case f.A:
			mp.ACheck(input, i, f)
		case f.B:
			mp.BCheck(input, i, f)
		case f.C:
			mp.CCheck(input, i, f)
		}

	}
	keyslice := slices.Sorted(maps.Keys(mp.mp))
	for _, val := range keyslice {
		newSlc = append(newSlc, input[val])
	}
	return newSlc
}

func (a *ABCCheck) ACheck(slc []string, ind int, f flagset) {

	for i := ind; i < min(len(slc), ind+f.N+1); i++ {
		if _, ok := a.mp[i]; !ok {
			a.mp[i] = struct{}{}
		}
	}
}

func (a *ABCCheck) BCheck(slc []string, ind int, f flagset) {
	for i := max(0, ind-f.N); i <= ind; i++ {
		if _, ok := a.mp[i]; !ok {
			a.mp[i] = struct{}{}
		}
	}
}

func (a *ABCCheck) CCheck(slc []string, ind int, f flagset) {
	for i := max(0, ind-f.N); i < min(len(slc), ind+f.N+1); i++ {
		if _, ok := a.mp[i]; !ok {
			a.mp[i] = struct{}{}
		}
	}
}
